package mail

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AutoLinkResult captures the outcome of a CRM auto-link attempt.
// Either field may be nil when no (unambiguous) match was found.
type AutoLinkResult struct {
	PersonID  *uuid.UUID
	CompanyID *uuid.UUID
}

// AutoLinkSender resolves an inbound sender address to CRM Person and/or
// Company records. Person match wins over Company match. Ambiguous matches
// (more than one result) are treated as no match and left nil, matching the
// spec's FR-006/FR-007 "exactly one" rule.
//
// The lookup is best-effort: any SQL error is logged at the caller and
// MUST NOT prevent the message from being persisted (FR-008).
func AutoLinkSender(
	ctx context.Context,
	pool *pgxpool.Pool,
	schema string,
	fromAddress string,
) (AutoLinkResult, error) {
	var out AutoLinkResult
	if fromAddress == "" {
		return out, nil
	}

	// 1. Exact Person match by primary email. CRM may not be installed on this
	// workspace, in which case the query errors — treat that as "no match".
	// LIMIT 2 is enough to detect ambiguity without scanning the whole table.
	personQ := fmt.Sprintf(
		`SELECT id FROM %q.person WHERE lower(emails_primary_email) = $1 LIMIT 2`,
		schema,
	)
	if matches := collectIDs(ctx, pool, personQ, fromAddress); len(matches) == 1 {
		id := matches[0]
		out.PersonID = &id
		return out, nil
	}

	// 2. Company by exact domain_name match. The previous LIKE '%domain%' on
	// website produced false positives (matching "notmydomain.com" for
	// "mydomain.com") and defeated the btree index on website.
	domain := DomainOf(fromAddress)
	if domain == "" {
		return out, nil
	}
	companyQ := fmt.Sprintf(
		`SELECT id FROM %q.company WHERE lower(domain_name) = $1 LIMIT 2`,
		schema,
	)
	if matches := collectIDs(ctx, pool, companyQ, domain); len(matches) == 1 {
		id := matches[0]
		out.CompanyID = &id
	}
	return out, nil
}

func collectIDs(ctx context.Context, pool *pgxpool.Pool, sql string, arg interface{}) []uuid.UUID {
	rows, err := pool.Query(ctx, sql, arg)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err == nil {
			out = append(out, id)
		}
	}
	return out
}

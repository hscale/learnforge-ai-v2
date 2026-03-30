package entity

import (
	"context"
	"fmt"

	"bpms/internal/core/models"
	"bpms/internal/core/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Relation describes a loaded relation from metadata.
type Relation struct {
	ID               uuid.UUID
	RelationType     string // ONE_TO_MANY, MANY_TO_ONE, etc.
	SourceObject     string // e.g., "person"
	SourceField      string // e.g., "companyId"
	SourceColumn     string // e.g., "company_id"
	TargetObject     string // e.g., "company"
}

// RelationResolver handles nested entity resolution via relation_metadata.
type RelationResolver struct {
	pool          *pgxpool.Pool
	repo          *repository.GenericRepo
	configBuilder *ConfigBuilder
}

// NewRelationResolver creates a new relation resolver.
func NewRelationResolver(pool *pgxpool.Pool, repo *repository.GenericRepo, configBuilder *ConfigBuilder) *RelationResolver {
	return &RelationResolver{pool: pool, repo: repo, configBuilder: configBuilder}
}

// LoadRelations loads all relations for an object in a workspace.
func (rr *RelationResolver) LoadRelations(ctx context.Context, workspaceID uuid.UUID, objectName string) ([]Relation, error) {
	rows, err := rr.pool.Query(ctx, `
		SELECT rm.id, rm.relation_type,
		       src.name_singular, sf.name, tgt.name_singular
		FROM metadata.relation_metadata rm
		JOIN metadata.object_metadata src ON src.id = rm.source_object_metadata_id
		JOIN metadata.field_metadata sf ON sf.id = rm.source_field_metadata_id
		JOIN metadata.object_metadata tgt ON tgt.id = rm.target_object_metadata_id
		WHERE rm.workspace_id = $1
		  AND (src.name_singular = $2 OR tgt.name_singular = $2)
	`, workspaceID, objectName)
	if err != nil {
		return nil, fmt.Errorf("load relations for %s: %w", objectName, err)
	}
	defer rows.Close()

	var relations []Relation
	for rows.Next() {
		var r Relation
		if err := rows.Scan(&r.ID, &r.RelationType, &r.SourceObject, &r.SourceField, &r.TargetObject); err != nil {
			return nil, fmt.Errorf("scan relation: %w", err)
		}
		r.SourceColumn = camelToSnake(r.SourceField)
		relations = append(relations, r)
	}
	return relations, rows.Err()
}

// ResolveRelated resolves related records for a given record.
// For example: given a company record, resolve all related people.
//
// For ONE_TO_MANY (company → people): query people WHERE company_id = record.id
// For MANY_TO_ONE (person → company): query company WHERE id = record.company_id
func (rr *RelationResolver) ResolveRelated(
	ctx context.Context,
	schema string,
	workspaceID uuid.UUID,
	record map[string]interface{},
	sourceObject string,
	relation Relation,
	first *int,
	after *string,
) (*models.Connection[map[string]interface{}], error) {
	var targetObjectName string
	var filter map[string]interface{}

	recordID, _ := record["id"].(uuid.UUID)

	if relation.SourceObject == sourceObject {
		// We're the source side
		switch relation.RelationType {
		case "MANY_TO_ONE":
			// source has FK → resolve single target
			targetObjectName = relation.TargetObject
			fkValue := record[relation.SourceColumn]
			if fkValue == nil {
				return emptyConnection(), nil
			}
			filter = map[string]interface{}{
				"id": map[string]interface{}{"eq": fkValue},
			}
		case "ONE_TO_MANY":
			// target has FK pointing at source → resolve many
			targetObjectName = relation.TargetObject
			filter = map[string]interface{}{
				relation.SourceField: map[string]interface{}{"eq": recordID},
			}
		}
	} else {
		// We're the target side (reverse resolution)
		switch relation.RelationType {
		case "MANY_TO_ONE":
			// Reverse: target→source means many source records point at us
			targetObjectName = relation.SourceObject
			filter = map[string]interface{}{
				relation.SourceColumn: map[string]interface{}{"eq": recordID},
			}
		case "ONE_TO_MANY":
			// Reverse: source→target, we are target, find source by FK
			targetObjectName = relation.SourceObject
			filter = map[string]interface{}{
				relation.SourceColumn: map[string]interface{}{"eq": recordID},
			}
		}
	}

	if targetObjectName == "" {
		return emptyConnection(), nil
	}

	// Get workspace metadata version for config
	var version int
	rr.pool.QueryRow(ctx, "SELECT metadata_version FROM core.workspace WHERE id = $1", workspaceID).Scan(&version)

	config, err := rr.configBuilder.BuildConfig(ctx, workspaceID, targetObjectName, version)
	if err != nil {
		return nil, fmt.Errorf("build config for %s: %w", targetObjectName, err)
	}

	return rr.repo.FindMany(ctx, schema, *config, filter, nil, first, after)
}

func emptyConnection() *models.Connection[map[string]interface{}] {
	return &models.Connection[map[string]interface{}]{
		Edges:      nil,
		PageInfo:   models.PageInfo{},
		TotalCount: 0,
	}
}

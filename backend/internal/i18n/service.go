package i18n

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Language represents a supported language.
type Language struct {
	ID          uuid.UUID `json:"id"`
	WorkspaceID uuid.UUID `json:"workspaceId"`
	Code        string    `json:"code"`
	Label       string    `json:"label"`
	NativeLabel *string   `json:"nativeLabel"`
	Direction   string    `json:"direction"`
	IsDefault   bool      `json:"isDefault"`
	IsActive    bool      `json:"isActive"`
}

// Translation represents a localized string.
type Translation struct {
	ID          uuid.UUID `json:"id"`
	WorkspaceID uuid.UUID `json:"workspaceId"`
	Namespace   string    `json:"namespace"`
	Key         string    `json:"key"`
	LangCode    string    `json:"langCode"`
	Value       string    `json:"value"`
	Source      string    `json:"source"`
	IsVerified  bool      `json:"isVerified"`
}

// TranslationStats holds coverage stats for a language.
type TranslationStats struct {
	LangCode        string  `json:"langCode"`
	TotalKeys       int     `json:"totalKeys"`
	TranslatedKeys  int     `json:"translatedKeys"`
	VerifiedKeys    int     `json:"verifiedKeys"`
	CoveragePercent float64 `json:"coveragePercent"`
}

// Service manages i18n operations.
type Service struct {
	pool *pgxpool.Pool
}

// NewService creates a new i18n service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Pool returns the database pool (for use by auto-translate).
func (s *Service) Pool() *pgxpool.Pool {
	return s.pool
}

// ListLanguages returns all languages for a workspace.
func (s *Service) ListLanguages(ctx context.Context, workspaceID uuid.UUID) ([]Language, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workspace_id, code, label, native_label, direction, is_default, is_active
		FROM metadata.language
		WHERE workspace_id = $1
		ORDER BY is_default DESC, code`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}
	defer rows.Close()

	var langs []Language
	for rows.Next() {
		var l Language
		if err := rows.Scan(&l.ID, &l.WorkspaceID, &l.Code, &l.Label,
			&l.NativeLabel, &l.Direction, &l.IsDefault, &l.IsActive); err != nil {
			return nil, fmt.Errorf("scan language: %w", err)
		}
		langs = append(langs, l)
	}
	return langs, nil
}

// AddLanguage creates a new language for the workspace.
func (s *Service) AddLanguage(ctx context.Context, lang Language) (*Language, error) {
	lang.ID = uuid.New()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.language (id, workspace_id, code, label, native_label, direction, is_default, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		lang.ID, lang.WorkspaceID, lang.Code, lang.Label,
		lang.NativeLabel, lang.Direction, lang.IsDefault, true)
	if err != nil {
		return nil, fmt.Errorf("add language: %w", err)
	}
	lang.IsActive = true
	return &lang, nil
}

// UpdateLanguage modifies a language.
func (s *Service) UpdateLanguage(ctx context.Context, id uuid.UUID, lang Language) (*Language, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE metadata.language SET label = $2, native_label = $3, direction = $4,
		       is_default = $5, is_active = $6
		WHERE id = $1`,
		id, lang.Label, lang.NativeLabel, lang.Direction, lang.IsDefault, lang.IsActive)
	if err != nil {
		return nil, fmt.Errorf("update language: %w", err)
	}
	// If setting as default, unset others
	if lang.IsDefault {
		s.pool.Exec(ctx, `
			UPDATE metadata.language SET is_default = false
			WHERE workspace_id = $1 AND id != $2`, lang.WorkspaceID, id)
	}
	lang.ID = id
	return &lang, nil
}

// RemoveLanguage deletes a language and its translations.
func (s *Service) RemoveLanguage(ctx context.Context, id uuid.UUID) (int, error) {
	// Get the language to find code and workspace
	var code string
	var wsID uuid.UUID
	var isDefault bool
	err := s.pool.QueryRow(ctx,
		`SELECT code, workspace_id, is_default FROM metadata.language WHERE id = $1`, id).
		Scan(&code, &wsID, &isDefault)
	if err != nil {
		return 0, fmt.Errorf("find language: %w", err)
	}
	if isDefault {
		return 0, fmt.Errorf("cannot remove the default language")
	}

	// Delete translations for this language
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM metadata.translation WHERE workspace_id = $1 AND lang_code = $2`,
		wsID, code)
	if err != nil {
		return 0, fmt.Errorf("delete translations: %w", err)
	}

	// Delete the language
	_, err = s.pool.Exec(ctx, `DELETE FROM metadata.language WHERE id = $1`, id)
	if err != nil {
		return 0, fmt.Errorf("delete language: %w", err)
	}

	return int(tag.RowsAffected()), nil
}

// GetTranslationsFlatMap returns all translations for a language as a flat namespace.key → value map.
func (s *Service) GetTranslationsFlatMap(ctx context.Context, workspaceID uuid.UUID, langCode string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT namespace, key, value
		FROM metadata.translation
		WHERE workspace_id = $1 AND lang_code = $2`,
		workspaceID, langCode)
	if err != nil {
		return nil, fmt.Errorf("get translations flat map: %w", err)
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var ns, key, value string
		if err := rows.Scan(&ns, &key, &value); err != nil {
			return nil, fmt.Errorf("scan translation: %w", err)
		}
		result[ns+"."+key] = value
	}
	return result, nil
}

// UpsertTranslation creates or updates a single translation.
func (s *Service) UpsertTranslation(ctx context.Context, t Translation) (*Translation, error) {
	t.ID = uuid.New()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO metadata.translation (id, workspace_id, namespace, key, lang_code, value, source, is_verified, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (workspace_id, namespace, key, lang_code)
		DO UPDATE SET value = $6, source = $7, is_verified = $8, updated_at = now()`,
		t.ID, t.WorkspaceID, t.Namespace, t.Key, t.LangCode, t.Value, t.Source, t.IsVerified)
	if err != nil {
		return nil, fmt.Errorf("upsert translation: %w", err)
	}
	return &t, nil
}

// BulkUpsertTranslations batch-inserts translations, skipping verified ones when source is "ai".
func (s *Service) BulkUpsertTranslations(ctx context.Context, workspaceID uuid.UUID, langCode string, translations map[string]string, namespace string, source string) (inserted, updated, skipped int, err error) {
	for key, value := range translations {
		// Check if verified translation exists (skip for AI source)
		if source == "ai" {
			var verified bool
			scanErr := s.pool.QueryRow(ctx, `
				SELECT is_verified FROM metadata.translation
				WHERE workspace_id = $1 AND namespace = $2 AND key = $3 AND lang_code = $4`,
				workspaceID, namespace, key, langCode).Scan(&verified)
			if scanErr == nil && verified {
				skipped++
				continue
			}
		}

		tag, execErr := s.pool.Exec(ctx, `
			INSERT INTO metadata.translation (id, workspace_id, namespace, key, lang_code, value, source, is_verified, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
			ON CONFLICT (workspace_id, namespace, key, lang_code)
			DO UPDATE SET value = $6, source = $7, is_verified = $8, updated_at = now()
			WHERE metadata.translation.is_verified = false OR $7 != 'ai'`,
			uuid.New(), workspaceID, namespace, key, langCode, value, source, source != "ai")
		if execErr != nil {
			return inserted, updated, skipped, fmt.Errorf("bulk upsert translation %s.%s: %w", namespace, key, execErr)
		}
		if tag.RowsAffected() > 0 {
			inserted++
		} else {
			skipped++
		}
	}
	return inserted, updated, skipped, nil
}

// GetTranslationStats returns coverage statistics for each language.
func (s *Service) GetTranslationStats(ctx context.Context, workspaceID uuid.UUID) ([]TranslationStats, error) {
	// Get total keys from default language (English)
	var totalKeys int
	s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM metadata.translation
		WHERE workspace_id = $1 AND lang_code = 'en'`, workspaceID).Scan(&totalKeys)

	rows, err := s.pool.Query(ctx, `
		SELECT lang_code, COUNT(*) as translated, COUNT(*) FILTER (WHERE is_verified) as verified
		FROM metadata.translation
		WHERE workspace_id = $1
		GROUP BY lang_code
		ORDER BY lang_code`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("get translation stats: %w", err)
	}
	defer rows.Close()

	var stats []TranslationStats
	for rows.Next() {
		var s TranslationStats
		if err := rows.Scan(&s.LangCode, &s.TranslatedKeys, &s.VerifiedKeys); err != nil {
			return nil, fmt.Errorf("scan stats: %w", err)
		}
		s.TotalKeys = totalKeys
		if totalKeys > 0 {
			s.CoveragePercent = float64(s.TranslatedKeys) / float64(totalKeys) * 100
		}
		stats = append(stats, s)
	}
	return stats, nil
}

// ListTranslations returns translations with optional filters.
func (s *Service) ListTranslations(ctx context.Context, workspaceID uuid.UUID, langCode string, namespace string) ([]Translation, error) {
	query := `
		SELECT id, workspace_id, namespace, key, lang_code, value, source, is_verified
		FROM metadata.translation
		WHERE workspace_id = $1`
	args := []any{workspaceID}
	argN := 2

	if langCode != "" {
		query += fmt.Sprintf(" AND lang_code = $%d", argN)
		args = append(args, langCode)
		argN++
	}
	if namespace != "" {
		query += fmt.Sprintf(" AND namespace = $%d", argN)
		args = append(args, namespace)
		argN++
	}
	query += " ORDER BY namespace, key"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list translations: %w", err)
	}
	defer rows.Close()

	var translations []Translation
	for rows.Next() {
		var t Translation
		if err := rows.Scan(&t.ID, &t.WorkspaceID, &t.Namespace, &t.Key,
			&t.LangCode, &t.Value, &t.Source, &t.IsVerified); err != nil {
			return nil, fmt.Errorf("scan translation: %w", err)
		}
		translations = append(translations, t)
	}
	return translations, nil
}

// GetAllEnglishKeys returns all English translation keys for a workspace (for auto-translate).
func (s *Service) GetAllEnglishKeys(ctx context.Context, workspaceID uuid.UUID) (map[string]map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT namespace, key, value
		FROM metadata.translation
		WHERE workspace_id = $1 AND lang_code = 'en'`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("get english keys: %w", err)
	}
	defer rows.Close()

	// namespace → key → value
	result := make(map[string]map[string]string)
	for rows.Next() {
		var ns, key, value string
		if err := rows.Scan(&ns, &key, &value); err != nil {
			return nil, fmt.Errorf("scan english key: %w", err)
		}
		if result[ns] == nil {
			result[ns] = make(map[string]string)
		}
		result[ns][key] = value
	}
	return result, nil
}

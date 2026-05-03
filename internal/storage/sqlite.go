package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// SQLiteRegistryStore implements RegistryStore using SQLite.
type SQLiteRegistryStore struct {
	db *sql.DB
}

// NewSQLiteRegistryStore creates a SQLite-backed registry store.
func NewSQLiteRegistryStore(db *sql.DB) (*SQLiteRegistryStore, error) {
	if err := migrateRegistrySchema(db); err != nil {
		return nil, fmt.Errorf("registry migration: %w", err)
	}
	return &SQLiteRegistryStore{db: db}, nil
}

func migrateRegistrySchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS organizations (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS published_primitives (
			key TEXT PRIMARY KEY,
			org_id TEXT NOT NULL,
			primitive_json TEXT NOT NULL,
			published_at DATETIME NOT NULL,
			downloads INTEGER DEFAULT 0,
			FOREIGN KEY (org_id) REFERENCES organizations(id)
		);
		CREATE TABLE IF NOT EXISTS api_keys (
			api_key TEXT PRIMARY KEY,
			org_id TEXT NOT NULL,
			FOREIGN KEY (org_id) REFERENCES organizations(id)
		);
	`)
	return err
}

func (s *SQLiteRegistryStore) CreateOrg(org *Organization) error {
	now := time.Now().UTC()
	org.CreatedAt = now
	org.UpdatedAt = now
	_, err := s.db.Exec(
		"INSERT INTO organizations (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		org.ID, org.Name, org.Description, org.CreatedAt, org.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("organization already exists or db error: %w", err)
	}
	return nil
}

func (s *SQLiteRegistryStore) GetOrg(id string) (*Organization, error) {
	org := &Organization{}
	err := s.db.QueryRow("SELECT id, name, description, created_at, updated_at FROM organizations WHERE id = ?", id).
		Scan(&org.ID, &org.Name, &org.Description, &org.CreatedAt, &org.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("organization not found")
	}
	if err != nil {
		return nil, err
	}
	return org, nil
}

func (s *SQLiteRegistryStore) ListOrgs() ([]*Organization, error) {
	rows, err := s.db.Query("SELECT id, name, description, created_at, updated_at FROM organizations ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*Organization
	for rows.Next() {
		org := &Organization{}
		if err := rows.Scan(&org.ID, &org.Name, &org.Description, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, org)
	}
	return result, rows.Err()
}

func (s *SQLiteRegistryStore) SetAPIKey(apiKey, orgID string) error {
	_, err := s.db.Exec("INSERT OR REPLACE INTO api_keys (api_key, org_id) VALUES (?, ?)", apiKey, orgID)
	return err
}

func (s *SQLiteRegistryStore) AuthenticateKey(apiKey string) (string, error) {
	var orgID string
	err := s.db.QueryRow("SELECT org_id FROM api_keys WHERE api_key = ?", apiKey).Scan(&orgID)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("unauthorized: invalid API key")
	}
	if err != nil {
		return "", err
	}
	return orgID, nil
}

func (s *SQLiteRegistryStore) Publish(orgID string, prims []*primitives.Primitive) (*PublishResponse, error) {
	// Verify org exists
	if _, err := s.GetOrg(orgID); err != nil {
		return nil, err
	}
	resp := &PublishResponse{}
	now := time.Now().UTC()
	for _, p := range prims {
		if errs := p.Validate(); len(errs) > 0 {
			resp.Errors = append(resp.Errors, errs[0].Message)
			continue
		}
		primJSON, _ := json.Marshal(p)
		key := orgID + "/" + p.ID
		_, err := s.db.Exec(
			"INSERT OR REPLACE INTO published_primitives (key, org_id, primitive_json, published_at) VALUES (?, ?, ?, ?)",
			key, orgID, string(primJSON), now,
		)
		if err != nil {
			resp.Errors = append(resp.Errors, err.Error())
			continue
		}
		resp.Published++
	}
	return resp, nil
}

func (s *SQLiteRegistryStore) Get(orgID, primitiveID string) (*PublishedPrimitive, error) {
	key := orgID + "/" + primitiveID
	var primJSON string
	pub := &PublishedPrimitive{}
	err := s.db.QueryRow(
		"SELECT org_id, primitive_json, published_at, downloads FROM published_primitives WHERE key = ?", key,
	).Scan(&pub.OrgID, &primJSON, &pub.PublishedAt, &pub.Downloads)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("primitive not found")
	}
	if err != nil {
		return nil, err
	}
	pub.Primitive = &primitives.Primitive{}
	if err := json.Unmarshal([]byte(primJSON), pub.Primitive); err != nil {
		return nil, err
	}
	// Increment downloads
	s.db.Exec("UPDATE published_primitives SET downloads = downloads + 1 WHERE key = ?", key)
	return pub, nil
}

func (s *SQLiteRegistryStore) Search(req SearchRequest) (*SearchResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 || req.PerPage > 100 {
		req.PerPage = 20
	}
	rows, err := s.db.Query("SELECT org_id, primitive_json, published_at, downloads FROM published_primitives")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var orgID, primJSON string
		var publishedAt time.Time
		var downloads int64
		if err := rows.Scan(&orgID, &primJSON, &publishedAt, &downloads); err != nil {
			continue
		}
		if req.OrgID != "" && orgID != req.OrgID {
			continue
		}
		p := &primitives.Primitive{}
		if err := json.Unmarshal([]byte(primJSON), p); err != nil {
			continue
		}
		if req.Kind != "" && string(p.Kind) != req.Kind {
			continue
		}
		score := matchScore(req.Query, p)
		if score > 0 || req.Query == "" {
			orgName := ""
			org, _ := s.GetOrg(orgID)
			if org != nil {
				orgName = org.Name
			}
			results = append(results, SearchResult{
				Primitive: p,
				OrgID:     orgID,
				OrgName:   orgName,
				Score:     score,
			})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		return results[j].Score < results[i].Score
	})
	total := len(results)
	start := (req.Page - 1) * req.PerPage
	if start >= total {
		results = nil
	} else {
		end := start + req.PerPage
		if end > total {
			end = total
		}
		results = results[start:end]
	}
	if results == nil {
		results = []SearchResult{}
	}
	return &SearchResponse{Results: results, Total: total, Page: req.Page, PerPage: req.PerPage}, nil
}

func (s *SQLiteRegistryStore) ListByOrg(orgID string) ([]*PublishedPrimitive, error) {
	rows, err := s.db.Query(
		"SELECT org_id, primitive_json, published_at, downloads FROM published_primitives WHERE org_id = ?", orgID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*PublishedPrimitive
	for rows.Next() {
		var primJSON string
		pub := &PublishedPrimitive{}
		if err := rows.Scan(&pub.OrgID, &primJSON, &pub.PublishedAt, &pub.Downloads); err != nil {
			continue
		}
		pub.Primitive = &primitives.Primitive{}
		json.Unmarshal([]byte(primJSON), pub.Primitive)
		result = append(result, pub)
	}
	return result, rows.Err()
}

func (s *SQLiteRegistryStore) Close() error { return s.db.Close() }

// SQLiteSnapshotStore implements SnapshotStore using SQLite.
type SQLiteSnapshotStore struct {
	db *sql.DB
}

// NewSQLiteSnapshotStore creates a SQLite-backed snapshot store.
func NewSQLiteSnapshotStore(db *sql.DB) (*SQLiteSnapshotStore, error) {
	if err := migrateSnapshotSchema(db); err != nil {
		return nil, fmt.Errorf("snapshot migration: %w", err)
	}
	return &SQLiteSnapshotStore{db: db}, nil
}

func migrateSnapshotSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS snapshots (
			id TEXT PRIMARY KEY,
			composition_id TEXT NOT NULL,
			version INTEGER NOT NULL,
			composition_json TEXT NOT NULL,
			hash TEXT NOT NULL,
			created_at DATETIME NOT NULL,
			created_by TEXT DEFAULT '',
			description TEXT DEFAULT '',
			tags_json TEXT DEFAULT '[]',
			UNIQUE(composition_id, version)
		);
		CREATE INDEX IF NOT EXISTS idx_snapshots_comp_id ON snapshots(composition_id);
	`)
	return err
}

func (s *SQLiteSnapshotStore) Save(compID string, tree compose.CompositionTree, createdBy, description string) (*Snapshot, error) {
	hash := computeHash(tree)

	// Check if latest has same hash
	var lastHash string
	s.db.QueryRow("SELECT hash FROM snapshots WHERE composition_id = ? ORDER BY version DESC LIMIT 1", compID).Scan(&lastHash)
	if lastHash == hash {
		return s.Latest(compID)
	}

	var maxVersion int
	s.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM snapshots WHERE composition_id = ?", compID).Scan(&maxVersion)
	version := maxVersion + 1

	compJSON, _ := json.Marshal(tree)
	snap := &Snapshot{
		ID:            fmt.Sprintf("%s_v%d", compID, version),
		Version:       version,
		Composition:   tree,
		Hash:          hash,
		CreatedAt:     time.Now().UTC(),
		CreatedBy:     createdBy,
		Description:   description,
		CompositionID: compID,
	}
	_, err := s.db.Exec(
		"INSERT INTO snapshots (id, composition_id, version, composition_json, hash, created_at, created_by, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		snap.ID, compID, version, string(compJSON), hash, snap.CreatedAt, createdBy, description,
	)
	if err != nil {
		return nil, err
	}
	return snap, nil
}

func (s *SQLiteSnapshotStore) Get(compID string, version int) (*Snapshot, error) {
	snap := &Snapshot{}
	var compJSON string
	err := s.db.QueryRow(
		"SELECT id, composition_id, version, composition_json, hash, created_at, created_by, description FROM snapshots WHERE composition_id = ? AND version = ?",
		compID, version,
	).Scan(&snap.ID, &snap.CompositionID, &snap.Version, &compJSON, &snap.Hash, &snap.CreatedAt, &snap.CreatedBy, &snap.Description)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("version %d not found for composition: %s", version, compID)
	}
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(compJSON), &snap.Composition)
	return snap, nil
}

func (s *SQLiteSnapshotStore) Latest(compID string) (*Snapshot, error) {
	snap := &Snapshot{}
	var compJSON string
	err := s.db.QueryRow(
		"SELECT id, composition_id, version, composition_json, hash, created_at, created_by, description FROM snapshots WHERE composition_id = ? ORDER BY version DESC LIMIT 1",
		compID,
	).Scan(&snap.ID, &snap.CompositionID, &snap.Version, &compJSON, &snap.Hash, &snap.CreatedAt, &snap.CreatedBy, &snap.Description)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no snapshots found for composition: %s", compID)
	}
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(compJSON), &snap.Composition)
	return snap, nil
}

func (s *SQLiteSnapshotStore) List(compID string) ([]*Snapshot, error) {
	rows, err := s.db.Query(
		"SELECT id, composition_id, version, composition_json, hash, created_at, created_by, description FROM snapshots WHERE composition_id = ? ORDER BY version DESC",
		compID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*Snapshot
	for rows.Next() {
		snap := &Snapshot{}
		var compJSON string
		if err := rows.Scan(&snap.ID, &snap.CompositionID, &snap.Version, &compJSON, &snap.Hash, &snap.CreatedAt, &snap.CreatedBy, &snap.Description); err != nil {
			continue
		}
		json.Unmarshal([]byte(compJSON), &snap.Composition)
		result = append(result, snap)
	}
	return result, rows.Err()
}

func (s *SQLiteSnapshotStore) Diff(compID string, fromVersion, toVersion int) (*DiffResult, error) {
	from, err := s.Get(compID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("from version: %w", err)
	}
	to, err := s.Get(compID, toVersion)
	if err != nil {
		return nil, fmt.Errorf("to version: %w", err)
	}
	result := &DiffResult{FromVersion: fromVersion, ToVersion: toVersion}
	if from.Composition.Root.Primitive != to.Composition.Root.Primitive {
		result.RootChanged = true
		result.Changes = append(result.Changes, DiffChange{
			Type: "modified", Path: "root.primitive",
			Old: from.Composition.Root.Primitive, New: to.Composition.Root.Primitive,
		})
	}
	fromChildren := collectChildPrimitives(&from.Composition)
	toChildren := collectChildPrimitives(&to.Composition)
	for id := range toChildren {
		if !fromChildren[id] {
			result.Changes = append(result.Changes, DiffChange{Type: "added", Path: "children", New: id})
		}
	}
	for id := range fromChildren {
		if !toChildren[id] {
			result.Changes = append(result.Changes, DiffChange{Type: "removed", Path: "children", Old: id})
		}
	}
	if from.Hash != to.Hash && !result.RootChanged && len(result.Changes) == 0 {
		result.Changes = append(result.Changes, DiffChange{Type: "modified", Path: "config"})
	}
	sort.Slice(result.Changes, func(i, j int) bool {
		return result.Changes[i].Path < result.Changes[j].Path
	})
	return result, nil
}

func (s *SQLiteSnapshotStore) Restore(compID string, version int) (*compose.CompositionTree, error) {
	snap, err := s.Get(compID, version)
	if err != nil {
		return nil, err
	}
	tree := snap.Composition
	return &tree, nil
}

func (s *SQLiteSnapshotStore) ListCompositions() ([]string, error) {
	rows, err := s.db.Query("SELECT DISTINCT composition_id FROM snapshots ORDER BY composition_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *SQLiteSnapshotStore) Close() error { return s.db.Close() }

// SQLitePolicyStore implements PolicyStore using SQLite.
type SQLitePolicyStore struct {
	db *sql.DB
}

// NewSQLitePolicyStore creates a SQLite-backed policy store.
func NewSQLitePolicyStore(db *sql.DB) (*SQLitePolicyStore, error) {
	if err := migratePolicySchema(db); err != nil {
		return nil, fmt.Errorf("policy migration: %w", err)
	}
	return &SQLitePolicyStore{db: db}, nil
}

func migratePolicySchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS policies (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			rules_json TEXT NOT NULL,
			enabled INTEGER DEFAULT 1,
			tags_json TEXT DEFAULT '[]',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			entry_id TEXT,
			timestamp DATETIME NOT NULL,
			composition_id TEXT DEFAULT '',
			user_role TEXT DEFAULT '',
			decision TEXT NOT NULL,
			violations INTEGER DEFAULT 0,
			policies_evaluated INTEGER DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_audit_timestamp ON audit_log(timestamp);
	`)
	return err
}

func (s *SQLitePolicyStore) AddPolicy(p *Policy) error {
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("policy id and name are required")
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	rulesJSON, _ := json.Marshal(p.Rules)
	tagsJSON, _ := json.Marshal(p.Tags)
	_, err := s.db.Exec(
		"INSERT OR REPLACE INTO policies (id, name, description, rules_json, enabled, tags_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		p.ID, p.Name, p.Description, string(rulesJSON), boolToInt(p.Enabled), string(tagsJSON), p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (s *SQLitePolicyStore) UpdatePolicy(p *Policy) error {
	p.UpdatedAt = time.Now().UTC()
	rulesJSON, _ := json.Marshal(p.Rules)
	tagsJSON, _ := json.Marshal(p.Tags)
	result, err := s.db.Exec(
		"UPDATE policies SET name=?, description=?, rules_json=?, enabled=?, tags_json=?, updated_at=? WHERE id=?",
		p.Name, p.Description, string(rulesJSON), boolToInt(p.Enabled), string(tagsJSON), p.UpdatedAt, p.ID,
	)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("policy not found: %s", p.ID)
	}
	return nil
}

func (s *SQLitePolicyStore) RemovePolicy(id string) error {
	_, err := s.db.Exec("DELETE FROM policies WHERE id = ?", id)
	return err
}

func (s *SQLitePolicyStore) GetPolicy(id string) (*Policy, bool, error) {
	p := &Policy{}
	var rulesJSON, tagsJSON string
	var enabled int
	err := s.db.QueryRow(
		"SELECT id, name, description, rules_json, enabled, tags_json, created_at, updated_at FROM policies WHERE id = ?", id,
	).Scan(&p.ID, &p.Name, &p.Description, &rulesJSON, &enabled, &tagsJSON, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	p.Enabled = enabled != 0
	json.Unmarshal([]byte(rulesJSON), &p.Rules)
	json.Unmarshal([]byte(tagsJSON), &p.Tags)
	return p, true, nil
}

func (s *SQLitePolicyStore) ListPolicies() ([]*Policy, error) {
	rows, err := s.db.Query("SELECT id, name, description, rules_json, enabled, tags_json, created_at, updated_at FROM policies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*Policy
	for rows.Next() {
		p := &Policy{}
		var rulesJSON, tagsJSON string
		var enabled int
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &rulesJSON, &enabled, &tagsJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		p.Enabled = enabled != 0
		json.Unmarshal([]byte(rulesJSON), &p.Rules)
		json.Unmarshal([]byte(tagsJSON), &p.Tags)
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *SQLitePolicyStore) AddAuditEntry(entry *AuditEntry) error {
	_, err := s.db.Exec(
		"INSERT INTO audit_log (entry_id, timestamp, composition_id, user_role, decision, violations, policies_evaluated) VALUES (?, ?, ?, ?, ?, ?, ?)",
		entry.ID, entry.Timestamp, entry.CompositionID, entry.UserRole, entry.Decision, entry.Violations, entry.PoliciesEval,
	)
	return err
}

func (s *SQLitePolicyStore) AuditLog(limit int) ([]AuditEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(
		"SELECT entry_id, timestamp, composition_id, user_role, decision, violations, policies_evaluated FROM audit_log ORDER BY timestamp DESC LIMIT ?", limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.CompositionID, &e.UserRole, &e.Decision, &e.Violations, &e.PoliciesEval); err != nil {
			continue
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (s *SQLitePolicyStore) Close() error { return s.db.Close() }

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

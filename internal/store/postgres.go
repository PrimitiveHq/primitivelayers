// Deprecated: This package is not actively used. It depends on PostgreSQL (pgx)
// which is not part of the current architecture.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// PostgresStore implements persistent storage for the registry.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a new PostgreSQL-backed store.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// SavePublisher inserts or updates a publisher.
func (s *PostgresStore) SavePublisher(ctx context.Context, pub *model.Publisher) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO publishers (id, name, email, url, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO UPDATE SET name=$2, email=$3, url=$4`,
		pub.ID, pub.Name, pub.Email, pub.URL, pub.CreatedAt,
	)
	return err
}

// SavePrimitiveSet inserts a primitive set and its primitives atomically.
func (s *PostgresStore) SavePrimitiveSet(ctx context.Context, set *model.PrimitiveSet) error {
	primsJSON, err := json.Marshal(set.Primitives)
	if err != nil {
		return fmt.Errorf("marshal primitives: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback after commit is a no-op

	_, err = tx.Exec(ctx,
		`INSERT INTO primitive_sets (id, publisher_id, name, version, description, primitives, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		set.ID, set.PublisherID, set.Name, set.Version, set.Description, primsJSON, set.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert primitive set: %w", err)
	}

	for _, p := range set.Primitives {
		if err := s.savePrimitiveInTx(ctx, tx, &p); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) savePrimitiveInTx(ctx context.Context, tx pgx.Tx, p *model.Primitive) error {
	inputJSON, err := json.Marshal(p.Input)
	if err != nil {
		return fmt.Errorf("marshal input schema: %w", err)
	}
	outputJSON, err := json.Marshal(p.Output)
	if err != nil {
		return fmt.Errorf("marshal output schema: %w", err)
	}
	constraintsJSON, err := json.Marshal(p.Constraints)
	if err != nil {
		return fmt.Errorf("marshal constraints: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO primitives (id, name, type, version, description, input_schema, output_schema, constraints, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (id, version) DO UPDATE
		 SET name=$2, type=$3, description=$5, input_schema=$6, output_schema=$7, constraints=$8, updated_at=$10`,
		p.ID, p.Name, string(p.Type), p.Version, p.Description, inputJSON, outputJSON, constraintsJSON,
		p.CreatedAt, time.Now(),
	)
	return err
}

func (s *PostgresStore) savePrimitive(ctx context.Context, p *model.Primitive) error {
	inputJSON, err := json.Marshal(p.Input)
	if err != nil {
		return fmt.Errorf("marshal input schema: %w", err)
	}
	outputJSON, err := json.Marshal(p.Output)
	if err != nil {
		return fmt.Errorf("marshal output schema: %w", err)
	}
	constraintsJSON, err := json.Marshal(p.Constraints)
	if err != nil {
		return fmt.Errorf("marshal constraints: %w", err)
	}

	_, err = s.pool.Exec(ctx,
		`INSERT INTO primitives (id, name, type, version, description, input_schema, output_schema, constraints, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (id, version) DO UPDATE
		 SET name=$2, type=$3, description=$5, input_schema=$6, output_schema=$7, constraints=$8, updated_at=$10`,
		p.ID, p.Name, string(p.Type), p.Version, p.Description, inputJSON, outputJSON, constraintsJSON,
		p.CreatedAt, time.Now(),
	)
	return err
}

// GetPrimitive retrieves the latest version of a primitive by ID.
func (s *PostgresStore) GetPrimitive(ctx context.Context, id string) (*model.Primitive, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, name, type, version, description, input_schema, output_schema, constraints, created_at, updated_at
		 FROM primitives WHERE id=$1 ORDER BY created_at DESC LIMIT 1`, id)

	return scanPrimitive(row)
}

// ListPrimitives returns all latest primitives.
func (s *PostgresStore) ListPrimitives(ctx context.Context) ([]*model.Primitive, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT ON (id) id, name, type, version, description, input_schema, output_schema, constraints, created_at, updated_at
		 FROM primitives ORDER BY id, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prims []*model.Primitive
	for rows.Next() {
		p, err := scanPrimitive(rows)
		if err != nil {
			return nil, err
		}
		prims = append(prims, p)
	}
	return prims, rows.Err()
}

// SaveComposition persists a composition.
func (s *PostgresStore) SaveComposition(ctx context.Context, comp *model.Composition) error {
	childrenJSON, err := json.Marshal(comp.Children)
	if err != nil {
		return fmt.Errorf("marshal children: %w", err)
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO compositions (id, name, description, children, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (id) DO UPDATE SET name=$2, description=$3, children=$4, updated_at=$6`,
		comp.ID, comp.Name, comp.Description, childrenJSON, comp.CreatedAt, comp.UpdatedAt,
	)
	return err
}

// scannable abstracts pgx.Row and pgx.Rows.
type scannable interface {
	Scan(dest ...interface{}) error
}

func scanPrimitive(row scannable) (*model.Primitive, error) {
	var p model.Primitive
	var pType string
	var inputJSON, outputJSON, constraintsJSON []byte

	if err := row.Scan(
		&p.ID, &p.Name, &pType, &p.Version, &p.Description,
		&inputJSON, &outputJSON, &constraintsJSON,
		&p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, err
	}

	p.Type = model.PrimitiveType(pType)
	if err := json.Unmarshal(inputJSON, &p.Input); err != nil {
		return nil, fmt.Errorf("unmarshal input schema: %w", err)
	}
	if err := json.Unmarshal(outputJSON, &p.Output); err != nil {
		return nil, fmt.Errorf("unmarshal output schema: %w", err)
	}
	if err := json.Unmarshal(constraintsJSON, &p.Constraints); err != nil {
		return nil, fmt.Errorf("unmarshal constraints: %w", err)
	}
	return &p, nil
}

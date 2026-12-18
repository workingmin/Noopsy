// Package migrate applies versioned SQL migrations and reports drift.
package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// DefaultTable stores applied versions outside the application schema.
const DefaultTable = "public.schema_migration"

var (
	filePattern  = regexp.MustCompile(`^(\d{4})_([a-z0-9_]+)\.sql$`)
	tablePattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*$`)
)

// Migration is one immutable SQL file.
type Migration struct {
	Version  string
	Name     string
	Checksum string
	SQL      string
}

// Status summarises applied, pending and drifted migrations.
type Status struct {
	Applied []string
	Pending []string
	Drifted []string
}

// Querier is satisfied by pgx.Conn and pgxpool.Pool.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Load reads NNNN_name.sql files, sorted by version and checksummed.
func Load(fsys fs.FS) ([]Migration, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("glob migrations: %w", err)
	}
	sort.Strings(names)

	out := make([]Migration, 0, len(names))
	seen := make(map[string]string, len(names))
	for _, name := range names {
		match := filePattern.FindStringSubmatch(name)
		if match == nil {
			return nil, fmt.Errorf("migration %q must match NNNN_lower_snake_case.sql", name)
		}
		version := match[1]
		if previous, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate migration version %s in %q and %q", version, previous, name)
		}
		seen[version] = name

		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		sum := sha256.Sum256(body)
		out = append(out, Migration{
			Version:  version,
			Name:     name,
			Checksum: hex.EncodeToString(sum[:]),
			SQL:      string(body),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no migrations found")
	}
	return out, nil
}

// ResolveDir finds the migrations directory for local runs and deployments.
func ResolveDir(explicit string) (string, error) {
	if explicit != "" {
		return validateDir(explicit)
	}
	for _, candidate := range []string{"migrations", "../migrations", "../../migrations", "../../../migrations"} {
		if _, err := validateDir(candidate); err == nil {
			return filepath.Abs(candidate)
		}
	}
	return "", fmt.Errorf("migrations directory not found; set NOOPSY_MIGRATIONS_DIR")
}

func validateDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			return abs, nil
		}
	}
	return "", fmt.Errorf("%s contains no .sql migrations", abs)
}

// OpenConn opens a single connection using the simple protocol so multi-statement
// migration files execute as one batch.
func OpenConn(ctx context.Context, url string) (*pgx.Conn, error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if cfg.RuntimeParams == nil {
		cfg.RuntimeParams = map[string]string{}
	}
	cfg.RuntimeParams["application_name"] = "tap-migrate"
	return pgx.ConnectConfig(ctx, cfg)
}

// Runner applies migrations under an advisory lock.
type Runner struct {
	Table   string
	LockKey int64
	Log     *slog.Logger
	now     func() time.Time
}

// NewRunner returns a runner with the default tracking table and lock key.
func NewRunner(log *slog.Logger) *Runner {
	return &Runner{
		Table:   DefaultTable,
		LockKey: 0x6e6f6f707379,
		Log:     log,
		now:     time.Now,
	}
}

// Apply executes pending migrations in order and returns applied versions.
func (r *Runner) Apply(ctx context.Context, conn *pgx.Conn, migrations []Migration) ([]string, error) {
	table, err := r.table()
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(ctx, createTableSQL(table)); err != nil {
		return nil, fmt.Errorf("create %s: %w", table, err)
	}
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", r.LockKey); err != nil {
		return nil, fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", r.LockKey); err != nil && r.Log != nil {
			r.Log.Warn("release_migration_lock_failed", "error", err)
		}
	}()

	applied, err := appliedChecksums(ctx, conn, table)
	if err != nil {
		return nil, err
	}
	appliedVersions := make([]string, 0, len(applied))
	for _, m := range migrations {
		if checksum, ok := applied[m.Version]; ok {
			if checksum != m.Checksum {
				return appliedVersions, fmt.Errorf("migration %s drift: applied checksum %s, file checksum %s", m.Name, checksum, m.Checksum)
			}
			appliedVersions = append(appliedVersions, m.Version)
			continue
		}
		start := r.now()
		if _, err := conn.Exec(ctx, m.SQL); err != nil {
			return appliedVersions, fmt.Errorf("apply %s: %w", m.Name, err)
		}
		elapsed := r.now().Sub(start)
		if _, err := conn.Exec(ctx,
			fmt.Sprintf("INSERT INTO %s (version, name, checksum, duration_ms) VALUES ($1, $2, $3, $4)", table),
			m.Version, m.Name, m.Checksum, elapsed.Milliseconds()); err != nil {
			return appliedVersions, fmt.Errorf("record %s: %w", m.Name, err)
		}
		if r.Log != nil {
			r.Log.Info("migration_applied", "version", m.Version, "name", m.Name, "duration_ms", elapsed.Milliseconds())
		}
		appliedVersions = append(appliedVersions, m.Version)
	}
	return appliedVersions, nil
}

// Status compares files with the tracking table without modifying it.
func (r *Runner) Status(ctx context.Context, q Querier, migrations []Migration) (Status, error) {
	table, err := r.table()
	if err != nil {
		return Status{}, err
	}
	var regclass *string
	if err := q.QueryRow(ctx, "SELECT to_regclass($1)::text", table).Scan(&regclass); err != nil {
		return Status{}, fmt.Errorf("inspect %s: %w", table, err)
	}
	if regclass == nil {
		status := Status{}
		for _, m := range migrations {
			status.Pending = append(status.Pending, m.Version)
		}
		return status, nil
	}
	applied, err := appliedChecksums(ctx, q, table)
	if err != nil {
		return Status{}, err
	}
	status := Status{}
	for _, m := range migrations {
		checksum, ok := applied[m.Version]
		switch {
		case !ok:
			status.Pending = append(status.Pending, m.Version)
		case checksum != m.Checksum:
			status.Drifted = append(status.Drifted, m.Version)
		default:
			status.Applied = append(status.Applied, m.Version)
		}
	}
	return status, nil
}

func (r *Runner) table() (string, error) {
	table := r.Table
	if table == "" {
		table = DefaultTable
	}
	if !tablePattern.MatchString(table) {
		return "", fmt.Errorf("invalid migration table %q", table)
	}
	return table, nil
}

func appliedChecksums(ctx context.Context, q Querier, table string) (map[string]string, error) {
	rows, err := q.Query(ctx, "SELECT version, checksum FROM "+table)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", table, err)
	}
	defer rows.Close()

	out := map[string]string{}
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, fmt.Errorf("scan %s: %w", table, err)
		}
		out[version] = checksum
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s: %w", table, err)
	}
	return out, nil
}

func createTableSQL(table string) string {
	return fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
  version     text PRIMARY KEY,
  name        text NOT NULL,
  checksum    text NOT NULL,
  duration_ms bigint NOT NULL DEFAULT 0,
  applied_by  text NOT NULL DEFAULT current_user,
  applied_at  timestamptz NOT NULL DEFAULT now()
)`, table)
}

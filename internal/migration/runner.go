package migration

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Runner struct {
	DB  *sql.DB
	Dir string
}

type File struct {
	Name string
	Path string
	Up   string
	Down string
}

func NewRunner(db *sql.DB, dir string) *Runner { return &Runner{DB: db, Dir: dir} }

func (r *Runner) ensureTable() error {
	_, err := r.DB.Exec(`CREATE TABLE IF NOT EXISTS migrations (
		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
		migration VARCHAR(255) NOT NULL UNIQUE,
		batch INT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`)
	return err
}

func (r *Runner) files() ([]File, error) {
	entries, err := os.ReadDir(r.Dir)
	if err != nil { return nil, err }
	var files []File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") { continue }
		path := filepath.Join(r.Dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil { return nil, err }
		up, down := splitSQL(string(b))
		files = append(files, File{Name: e.Name(), Path: path, Up: up, Down: down})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}

func splitSQL(s string) (string, string) {
	upMarker := "-- +migrate Up"
	downMarker := "-- +migrate Down"
	if !strings.Contains(s, downMarker) {
		return strings.TrimSpace(strings.ReplaceAll(s, upMarker, "")), ""
	}
	parts := strings.SplitN(s, downMarker, 2)
	up := strings.TrimSpace(strings.ReplaceAll(parts[0], upMarker, ""))
	down := strings.TrimSpace(parts[1])
	return up, down
}

func (r *Runner) applied() (map[string]int, int, error) {
	rows, err := r.DB.Query("SELECT migration, batch FROM migrations ORDER BY id ASC")
	if err != nil { return nil, 0, err }
	defer rows.Close()
	m := map[string]int{}
	maxBatch := 0
	for rows.Next() {
		var name string
		var batch int
		if err := rows.Scan(&name, &batch); err != nil { return nil, 0, err }
		m[name] = batch
		if batch > maxBatch { maxBatch = batch }
	}
	return m, maxBatch, rows.Err()
}

func (r *Runner) Up() error {
	if err := r.ensureTable(); err != nil { return err }
	files, err := r.files(); if err != nil { return err }
	applied, maxBatch, err := r.applied(); if err != nil { return err }
	batch := maxBatch + 1
	for _, f := range files {
		if _, ok := applied[f.Name]; ok { continue }
		if strings.TrimSpace(f.Up) == "" { continue }
		if _, err := r.DB.Exec(f.Up); err != nil { return fmt.Errorf("%s: %w", f.Name, err) }
		if _, err := r.DB.Exec("INSERT INTO migrations (migration, batch, created_at) VALUES (?, ?, ?)", f.Name, batch, time.Now()); err != nil { return err }
		fmt.Println("Migrated:", f.Name)
	}
	return nil
}

func (r *Runner) Down() error {
	if err := r.ensureTable(); err != nil { return err }
	_, maxBatch, err := r.applied(); if err != nil { return err }
	if maxBatch == 0 { fmt.Println("Nothing to rollback"); return nil }
	rows, err := r.DB.Query("SELECT migration FROM migrations WHERE batch = ? ORDER BY id DESC", maxBatch)
	if err != nil { return err }
	defer rows.Close()
	var names []string
	for rows.Next() { var n string; if err := rows.Scan(&n); err != nil { return err }; names = append(names, n) }
	files, err := r.files(); if err != nil { return err }
	byName := map[string]File{}
	for _, f := range files { byName[f.Name] = f }
	for _, name := range names {
		f, ok := byName[name]; if !ok { return fmt.Errorf("migration file not found: %s", name) }
		if strings.TrimSpace(f.Down) != "" {
			if _, err := r.DB.Exec(f.Down); err != nil { return fmt.Errorf("%s: %w", name, err) }
		}
		if _, err := r.DB.Exec("DELETE FROM migrations WHERE migration = ?", name); err != nil { return err }
		fmt.Println("Rolled back:", name)
	}
	return nil
}

func (r *Runner) Fresh() error {
	if err := r.ensureTable(); err != nil { return err }
	for {
		_, maxBatch, err := r.applied(); if err != nil { return err }
		if maxBatch == 0 { break }
		if err := r.Down(); err != nil { return err }
	}
	return r.Up()
}

func (r *Runner) Status(w io.Writer) error {
	if err := r.ensureTable(); err != nil { return err }
	files, err := r.files(); if err != nil { return err }
	applied, _, err := r.applied(); if err != nil { return err }
	for _, f := range files {
		status := "pending"
		if _, ok := applied[f.Name]; ok { status = "ran" }
		fmt.Fprintf(w, "%s\t%s\n", status, f.Name)
	}
	return nil
}

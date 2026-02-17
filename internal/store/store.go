package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/oklog/ulid/v2"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS tasks (
    id          TEXT PRIMARY KEY,
    summary     TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'todo',
    position    INTEGER NOT NULL DEFAULT 0,
    notes       TEXT,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_position ON tasks(position);
`

// Task represents a single todo item.
type Task struct {
	ID        string `json:"id"`
	Summary   string `json:"summary"`
	Status    string `json:"status"`
	Position  int    `json:"position"`
	Notes     string `json:"notes,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Store manages the SQLite database.
type Store struct {
	db *sql.DB
}

// DefaultDBPath returns the default database path.
func DefaultDBPath() string {
	if p := os.Getenv("TODO_DB"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".todo-mgmt", "tasks.db")
}

// New opens or creates a store at the given path.
func New(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("creating db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("setting WAL mode: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("applying schema: %w", err)
	}

	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Add creates a new task and returns it.
func (s *Store) Add(summary string) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	// Get next position
	var maxPos int
	s.db.QueryRow("SELECT COALESCE(MAX(position), -1) FROM tasks WHERE status = 'todo'").Scan(&maxPos)

	t := &Task{
		ID:        ulid.Make().String(),
		Summary:   summary,
		Status:    "todo",
		Position:  maxPos + 1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := s.db.Exec(`INSERT INTO tasks (id, summary, status, position, created_at, updated_at)
		VALUES (?,?,?,?,?,?)`, t.ID, t.Summary, t.Status, t.Position, t.CreatedAt, t.UpdatedAt)
	return t, err
}

// Next returns the next task to work on (first todo by position).
func (s *Store) Next() (*Task, error) {
	var t Task
	var notes sql.NullString
	err := s.db.QueryRow(`SELECT id, summary, status, position, notes, created_at, updated_at
		FROM tasks WHERE status = 'todo' ORDER BY position ASC LIMIT 1`).
		Scan(&t.ID, &t.Summary, &t.Status, &t.Position, &notes, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	t.Notes = notes.String
	return &t, err
}

// List returns tasks filtered by status. Empty status returns all non-done.
func (s *Store) List(status string, all bool) ([]Task, error) {
	var query string
	var args []interface{}

	if all {
		query = "SELECT id, summary, status, position, notes, created_at, updated_at FROM tasks ORDER BY position ASC"
	} else if status != "" {
		query = "SELECT id, summary, status, position, notes, created_at, updated_at FROM tasks WHERE status = ? ORDER BY position ASC"
		args = append(args, status)
	} else {
		query = "SELECT id, summary, status, position, notes, created_at, updated_at FROM tasks WHERE status IN ('todo', 'active') ORDER BY position ASC"
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var notes sql.NullString
		if err := rows.Scan(&t.ID, &t.Summary, &t.Status, &t.Position, &notes, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Notes = notes.String
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// SetStatus changes a task's status. Returns the updated task.
func (s *Store) SetStatus(id, status string) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	task, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, fmt.Errorf("task not found: %s", id)
	}

	_, err = s.db.Exec("UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?", status, now, task.ID)
	if err != nil {
		return nil, err
	}
	task.Status = status
	task.UpdatedAt = now
	return task, nil
}

// AddNote appends a note to a task.
func (s *Store) AddNote(id, note string) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	task, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, fmt.Errorf("task not found: %s", id)
	}

	newNotes := task.Notes
	if newNotes != "" {
		newNotes += "\n"
	}
	newNotes += note

	_, err = s.db.Exec("UPDATE tasks SET notes = ?, updated_at = ? WHERE id = ?", newNotes, now, task.ID)
	if err != nil {
		return nil, err
	}
	task.Notes = newNotes
	task.UpdatedAt = now
	return task, nil
}

// Get retrieves a task by ID or ID prefix.
func (s *Store) Get(id string) (*Task, error) {
	var t Task
	var notes sql.NullString

	// Try exact match first
	err := s.db.QueryRow(`SELECT id, summary, status, position, notes, created_at, updated_at
		FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Summary, &t.Status, &t.Position, &notes, &t.CreatedAt, &t.UpdatedAt)

	if err == sql.ErrNoRows {
		// Try prefix match
		rows, err := s.db.Query(`SELECT id, summary, status, position, notes, created_at, updated_at
			FROM tasks WHERE id LIKE ? || '%'`, id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var matches []Task
		for rows.Next() {
			var m Task
			var n sql.NullString
			if err := rows.Scan(&m.ID, &m.Summary, &m.Status, &m.Position, &n, &m.CreatedAt, &m.UpdatedAt); err != nil {
				return nil, err
			}
			m.Notes = n.String
			matches = append(matches, m)
		}
		if len(matches) == 0 {
			return nil, nil
		}
		if len(matches) > 1 {
			return nil, fmt.Errorf("ambiguous ID prefix %q matches %d tasks", id, len(matches))
		}
		return &matches[0], nil
	}
	if err != nil {
		return nil, err
	}
	t.Notes = notes.String
	return &t, nil
}

// Clear removes all done/skipped tasks.
func (s *Store) Clear() (int, error) {
	res, err := s.db.Exec("DELETE FROM tasks WHERE status IN ('done', 'skipped')")
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

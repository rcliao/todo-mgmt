package store

import (
	"path/filepath"
	"testing"
)

func tempDB(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestAddAndNext(t *testing.T) {
	s := tempDB(t)

	t1, err := s.Add("first task")
	if err != nil {
		t.Fatal(err)
	}
	t2, _ := s.Add("second task")

	next, err := s.Next()
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != t1.ID {
		t.Fatalf("expected first task, got %s", next.Summary)
	}
	_ = t2 // used
}

func TestDoneAndNext(t *testing.T) {
	s := tempDB(t)

	t1, _ := s.Add("first")
	s.Add("second")

	s.SetStatus(t1.ID, "done")

	next, _ := s.Next()
	if next == nil || next.Summary != "second" {
		t.Fatal("expected second task after first is done")
	}
}

func TestList(t *testing.T) {
	s := tempDB(t)

	s.Add("task one")
	s.Add("task two")
	t3, _ := s.Add("task three")
	s.SetStatus(t3.ID, "done")

	// Default list: todo + active
	tasks, _ := s.List("", false)
	if len(tasks) != 2 {
		t.Fatalf("expected 2 pending tasks, got %d", len(tasks))
	}

	// All
	tasks, _ = s.List("", true)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 total tasks, got %d", len(tasks))
	}

	// By status
	tasks, _ = s.List("done", false)
	if len(tasks) != 1 {
		t.Fatalf("expected 1 done task, got %d", len(tasks))
	}
}

func TestAddNote(t *testing.T) {
	s := tempDB(t)

	task, _ := s.Add("task with notes")
	s.AddNote(task.ID, "first note")
	s.AddNote(task.ID, "second note")

	got, _ := s.Get(task.ID)
	if got.Notes != "first note\nsecond note" {
		t.Fatalf("unexpected notes: %q", got.Notes)
	}
}

func TestPrefixMatch(t *testing.T) {
	s := tempDB(t)

	task, _ := s.Add("prefix test")

	// Use first 8 chars of ULID
	prefix := task.ID[:8]
	got, err := s.Get(prefix)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != task.ID {
		t.Fatal("prefix match failed")
	}
}

func TestClear(t *testing.T) {
	s := tempDB(t)

	s.Add("keep")
	t2, _ := s.Add("done one")
	t3, _ := s.Add("skip one")
	s.SetStatus(t2.ID, "done")
	s.SetStatus(t3.ID, "skipped")

	n, _ := s.Clear()
	if n != 2 {
		t.Fatalf("expected 2 cleared, got %d", n)
	}

	tasks, _ := s.List("", true)
	if len(tasks) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(tasks))
	}
}

func TestNextEmpty(t *testing.T) {
	s := tempDB(t)
	next, err := s.Next()
	if err != nil {
		t.Fatal(err)
	}
	if next != nil {
		t.Fatal("expected nil for empty list")
	}
}

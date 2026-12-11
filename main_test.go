package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskLifecycle(t *testing.T) {
	store := taskStore{path: filepath.Join(t.TempDir(), "tasks.json")}
	steps := []struct {
		args []string
		want string
	}{
		{[]string{"list"}, "No tasks yet.\n"},
		{[]string{"add", "Read", "a book"}, "Added task 1: Read a book\n"},
		{[]string{"add", "Buy groceries"}, "Added task 2: Buy groceries\n"},
		{[]string{"done", "1"}, "Completed task 1.\n"},
		{[]string{"done", "1"}, "Completed task 1.\n"},
		{[]string{"list"}, "[x] 1  Read a book\n[ ] 2  Buy groceries\n"},
	}
	for _, step := range steps {
		var output bytes.Buffer
		if err := run(step.args, &output, store); err != nil {
			t.Fatalf("run(%q): %v", step.args, err)
		}
		if got := output.String(); got != step.want {
			t.Errorf("run(%q) = %q, want %q", step.args, got, step.want)
		}
	}
}

func TestAddPreservesMalformedTaskFile(t *testing.T) {
	store := taskStore{path: filepath.Join(t.TempDir(), "tasks.json")}
	original := []byte(`[{"id":1,`)
	if err := os.WriteFile(store.path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"add", "Another task"}, io.Discard, store); err == nil {
		t.Fatal("add succeeded with malformed JSON")
	}
	contents, err := os.ReadFile(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(contents, original) {
		t.Errorf("task file changed to %q, want %q", contents, original)
	}
	if _, err := os.Stat(store.path + ".lock"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("update lock should be gone after the failed add, got %v", err)
	}
}

func TestAddWhileAnotherUpdateHoldsLock(t *testing.T) {
	store := taskStore{path: filepath.Join(t.TempDir(), "tasks.json")}
	if err := os.WriteFile(store.path+".lock", nil, 0600); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"add", "My task"}, io.Discard, store)
	if err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("add with an active lock returned %v, want a lock error", err)
	}
	if _, err := os.Stat(store.path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("task file should still be absent, got %v", err)
	}
}

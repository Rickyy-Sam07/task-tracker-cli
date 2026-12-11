package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type taskStore struct {
	path string
}

func (s taskStore) load() ([]task, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return []task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", s.path, err)
	}

	var tasks []task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("decode %s: %w", s.path, err)
	}
	if tasks == nil {
		return nil, fmt.Errorf("decode %s: expected a JSON array of tasks", s.path)
	}
	return tasks, nil
}

func (s taskStore) update(change func([]task) ([]task, error)) (err error) {
	lockPath := s.path + ".lock"
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is locked by another update", s.path)
	}
	if err != nil {
		return fmt.Errorf("lock %s: %w", s.path, err)
	}
	defer func() {
		if removeErr := os.Remove(lockPath); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("release %s: %w", lockPath, removeErr))
		}
	}()
	if err := lock.Close(); err != nil {
		return fmt.Errorf("close %s: %w", lockPath, err)
	}

	tasks, err := s.load()
	if err != nil {
		return err
	}
	tasks, err = change(tasks)
	if err != nil {
		return err
	}
	return s.save(tasks)
}

func (s taskStore) save(tasks []task) error {
	file, err := os.CreateTemp(filepath.Dir(s.path), ".tasks-*.json")
	if err != nil {
		return fmt.Errorf("create temporary task file: %w", err)
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	writeErr := encoder.Encode(tasks)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write task file: %w", err)
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return fmt.Errorf("replace %s: %w", s.path, err)
	}
	return nil
}

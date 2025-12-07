package storage

import (
    "errors"
    "fmt"
    "io"
    "os"
    "path/filepath"
)

type FSStorage struct {
    Root string
}

func NewFSStorage(root string) *FSStorage {
    return &FSStorage{Root: root}
}

func (s *FSStorage) fullPath(owner, path string) string {
    return filepath.Join(s.Root, owner, filepath.FromSlash(path))
}

func (s *FSStorage) Put(owner, path string, r io.Reader) error {
    fpath := s.fullPath(owner, path)

    if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
        return fmt.Errorf("mkdir: %w", err)
    }

    f, err := os.Create(fpath)
    if err != nil {
        return fmt.Errorf("create: %w", err)
    }
    defer f.Close()

    if _, err := io.Copy(f, r); err != nil {
        return fmt.Errorf("write: %w", err)
    }

    return nil
}

func (s *FSStorage) Get(owner, path string) (io.ReadSeekCloser, error) {
    fpath := s.fullPath(owner, path)

    f, err := os.Open(fpath)
    if err != nil {
        if errors.Is(err, os.ErrNotExist) {
            return nil, err
        }
        return nil, fmt.Errorf("open: %w", err)
    }

    return f, nil
}

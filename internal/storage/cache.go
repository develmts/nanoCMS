package storage

import (
    "bytes"
    "fmt"
    "io"
    "io/ioutil"
    "sync"
)

type CachedStorage struct {
    FS    *FSStorage
    cache map[string][]byte
    mu    sync.RWMutex
}

func NewCachedStorage(fsroot string) *CachedStorage {
    return &CachedStorage{
        FS:    NewFSStorage(fsroot),
        cache: make(map[string][]byte),
    }
}

func (c *CachedStorage) key(owner, path string) string {
    return owner + "/" + path
}

func (c *CachedStorage) Put(owner, path string, r io.Reader) error {
    // Primer escriu al FS real
    buf, err := ioutil.ReadAll(r)
    if err != nil {
        return fmt.Errorf("read body: %w", err)
    }

    if err := c.FS.Put(owner, path, bytes.NewReader(buf)); err != nil {
        return err
    }

    // Actualitza cache
    c.mu.Lock()
    c.cache[c.key(owner, path)] = buf
    c.mu.Unlock()

    return nil
}

func (c *CachedStorage) Get(owner, path string) (io.ReadSeekCloser, error) {
    k := c.key(owner, path)

    c.mu.RLock()
    data, ok := c.cache[k]
    c.mu.RUnlock()

    if ok {
        return newInMemoryReader(data), nil
    }

    f, err := c.FS.Get(owner, path)
    if err != nil {
        return nil, err
    }

    // Carreguem a memòria
    buf, err := ioutil.ReadAll(f)
    f.Close()
    if err != nil {
        return nil, fmt.Errorf("copy to cache: %w", err)
    }

    c.mu.Lock()
    c.cache[k] = buf
    c.mu.Unlock()

    return newInMemoryReader(buf), nil
}

type memReader struct {
    *bytes.Reader
}

func newInMemoryReader(b []byte) io.ReadSeekCloser {
    return &memReader{Reader: bytes.NewReader(b)}
}

func (m *memReader) Close() error { return nil }

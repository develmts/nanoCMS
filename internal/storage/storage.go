package storage

import "io"

type ReadSeekCloser interface {
	io.Reader
	io.Seeker
	io.Closer
}

type Storage interface {
    Put(owner, path string, r io.Reader) error
    Get(owner, path string) (io.ReadSeekCloser, error)
}

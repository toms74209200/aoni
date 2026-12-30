package spool

import (
	"errors"
	"io"
	"math"
	"os"
)

type unnamed struct {
	io.Reader
	io.WriteCloser
}

func Open() (io.ReadWriteCloser, error) {
	file, err := os.CreateTemp("", "aoni-telemetry-")
	if err != nil {
		return nil, err
	}
	err = os.Remove(file.Name())
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return unnamed{Reader: io.NewSectionReader(file, 0, math.MaxInt64), WriteCloser: file}, nil
}

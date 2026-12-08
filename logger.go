package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"os"
)

const (
	LinkoLogFile = "LINKO_LOG_FILE"
	BufSize      = 8192
)

type closeFunc func() error

func initializeLogger() (*log.Logger, closeFunc, error) {
	w := io.Writer(os.Stderr)

	var file *os.File
	var bufWriter *bufio.Writer
	var err error
	filename := os.Getenv(LinkoLogFile)
	if filename != "" {
		file, err = os.Create(filename)
		if err == nil {
			bufWriter = bufio.NewWriterSize(file, BufSize)
			w = io.MultiWriter(w, bufWriter)
		}
	}

	cf := func() error {
		var resErr error
		if bufWriter != nil && file != nil {
			bufErr := bufWriter.Flush()
			closeErr := file.Close()
			resErr = errors.Join(bufErr, closeErr)
		}
		return resErr
	}
	return log.New(w, "", log.LstdFlags), cf, err
}

package main

import (
	"bufio"
	"errors"
	"log/slog"
	"os"
)

const (
	LinkoLogFile = "LINKO_LOG_FILE"
	BufSize      = 8192
)

type closeFunc func() error

func initializeLogger() (*slog.Logger, closeFunc, error) {
	debugHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	var infoHandler slog.Handler
	var file *os.File
	var bufWriter *bufio.Writer
	var fileCreationErr error
	filename := os.Getenv(LinkoLogFile)
	if filename != "" {
		file, fileCreationErr = os.Create(filename)
		if fileCreationErr == nil {
			bufWriter = bufio.NewWriterSize(file, BufSize)
			infoHandler = slog.NewTextHandler(bufWriter, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			})
		}
	}

	cf := func() error {
		var err error
		if bufWriter != nil && file != nil {
			bufErr := bufWriter.Flush()
			closeErr := file.Close()
			err = errors.Join(bufErr, closeErr)
		}
		return err
	}

	handler := slog.Handler(debugHandler)
	if infoHandler != nil {
		handler = slog.NewMultiHandler(debugHandler, infoHandler)
	}

	return slog.New(handler), cf, fileCreationErr
}

package main

import (
	"io"
	"log"
	"os"
)

const LinkoLogFile = "LINKO_LOG_FILE"

func initializeLogger() *log.Logger {
	w := io.Writer(os.Stderr)

	filename := os.Getenv(LinkoLogFile)
	var err error
	if filename != "" {
		var file *os.File
		file, err = os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err == nil {
			w = io.MultiWriter(w, file)
		}
	}

	logger := log.New(w, "", log.LstdFlags)
	if err != nil {
		logger.Printf("Failed to open file %s from env %s", filename, LinkoLogFile)
	}

	return logger
}

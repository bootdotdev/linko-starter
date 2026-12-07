package main

import (
	"io"
	"log"
	"os"
)

const LinkoLogFile = "LINKO_LOG_FILE"

func initializeLogger() (*log.Logger, error) {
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

	return log.New(w, "", log.LstdFlags), err
}

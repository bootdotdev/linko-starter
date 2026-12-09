package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"boot.dev/linko/internal/store"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	httpPort := flag.Int("port", 8899, "port to listen on")
	dataDir := flag.String("data", "./data", "directory to store data")
	flag.Parse()

	status := run(ctx, cancel, *httpPort, *dataDir)
	cancel()
	os.Exit(status)
}

func run(ctx context.Context, cancel context.CancelFunc, httpPort int, dataDir string) int {
	logger, fileCloseFunc, err := initializeLogger()
	defer func() {
		closeErr := fileCloseFunc()
		if closeErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, closeErr)
		}
	}()
	if err != nil {
		logger.Error("Failed to initialize logger",
			"error", err,
		)
	}

	st, err := store.New(dataDir, logger)
	if err != nil {
		logger.Error("failed to create store",
			"error", err,
		)
		return 1
	}

	s := newServer(*st, httpPort, cancel, logger)
	var serverErr error
	go func() {
		serverErr = s.start()
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	logger.Debug("Linko is shutting down")
	if err := s.shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown server",
			"error", err,
		)
		return 1
	}
	if serverErr != nil {
		logger.Error("server error",
			"error", serverErr,
		)
		return 1
	}
	return 0
}

package logger

import (
	"io"
	"log"
	"os"
)

// New создает логгер. Если LOG_FILE задан, пишет в файл и stdout.
// Если нет — только в stdout.
func New() (*log.Logger, func()) {
	const prefix = "APP: "
	flags := log.Ldate | log.Ltime | log.Lshortfile

	path := os.Getenv("LOG_FILE")
	if path == "" {
		return log.New(os.Stdout, prefix, flags), func() {}
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		l := log.New(os.Stdout, prefix, flags)
		l.Printf("cannot open log file %q, logging to stdout only: %v", path, err)
		return l, func() {}
	}
	return log.New(io.MultiWriter(os.Stdout, f), prefix, flags), func() { f.Close() }
}

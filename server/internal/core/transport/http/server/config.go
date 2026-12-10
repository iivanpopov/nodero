package server

import "time"

type Config struct {
	Port            string
	ShutdownTimeout time.Duration
	Title           string
	Version         string
}

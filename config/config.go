package config

import "runtime"

type Config struct {
	InputDir  string
	OutputDir string
	Bitrate   string
	Threads   int
}

var ValidBitrates = []string{"128k", "160k", "192k", "256k", "320k"}

func NewDefault() *Config {
	return &Config{
		Bitrate: "192k",
		Threads: runtime.NumCPU(),
	}
}

func (c *Config) IsValid() bool {
	return c.InputDir != "" && c.OutputDir != ""
}

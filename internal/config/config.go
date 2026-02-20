package config

import (
	"fmt"
	"strings"
	"time"
)

type Config struct {
	Channel   string
	From      time.Time
	To        time.Time
	OutputDir string
	Media     bool
	Workers   int
	Verbose   bool
}

func Validate(cfg *Config) error {
	if cfg.Channel == "" {
		return fmt.Errorf("--channel is required")
	}
	if cfg.From.IsZero() {
		return fmt.Errorf("--from is required")
	}
	if cfg.To.IsZero() {
		return fmt.Errorf("--to is required")
	}
	if cfg.To.Before(cfg.From) {
		return fmt.Errorf("--to must be on or after --from")
	}
	if cfg.Workers < 1 {
		return fmt.Errorf("--workers must be at least 1")
	}
	return nil
}

func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func NormalizeChannel(raw string) string {
	s := raw
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "t.me/s/")
	s = strings.TrimPrefix(s, "t.me/")
	s = strings.TrimPrefix(s, "@")
	s = strings.TrimRight(s, "/")
	return s
}

package config

import (
	"testing"
	"time"
)

func TestNormalizeChannel(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"durov", "durov"},
		{"@durov", "durov"},
		{"t.me/durov", "durov"},
		{"t.me/durov/", "durov"},
		{"https://t.me/durov", "durov"},
		{"http://t.me/durov", "durov"},
		{"https://t.me/s/durov", "durov"},
		{"t.me/s/durov", "durov"},
		{"https://t.me/s/durov/", "durov"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := NormalizeChannel(tt.input)
			if got != tt.want {
				t.Errorf("NormalizeChannel(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2024-03-15")
	if err != nil {
		t.Fatalf("ParseDate returned error: %v", err)
	}
	want := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("ParseDate(\"2024-03-15\") = %v, want %v", got, want)
	}

	_, err = ParseDate("not-a-date")
	if err == nil {
		t.Error("ParseDate(\"not-a-date\") should return error")
	}
}

func TestValidate(t *testing.T) {
	valid := &Config{
		Channel: "durov",
		From:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
		Workers: 4,
	}
	if err := Validate(valid); err != nil {
		t.Errorf("Validate(valid) = %v, want nil", err)
	}

	tests := []struct {
		name   string
		modify func(c *Config)
	}{
		{"missing channel", func(c *Config) { c.Channel = "" }},
		{"missing from", func(c *Config) { c.From = time.Time{} }},
		{"missing to", func(c *Config) { c.To = time.Time{} }},
		{"to before from", func(c *Config) {
			c.From = time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
			c.To = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		}},
		{"zero workers", func(c *Config) { c.Workers = 0 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := *valid
			tt.modify(&cfg)
			if err := Validate(&cfg); err == nil {
				t.Error("Validate should return error")
			}
		})
	}
}

package config

import (
	"testing"
	"time"
)

func TestExpandEnv(t *testing.T) {
	t.Setenv("WEBSITE_TEST_PWD", "s3cret")
	t.Setenv("WEBSITE_TEST_EMPTY", "")

	cases := map[string]string{
		"${WEBSITE_TEST_PWD}":             "s3cret",
		"${WEBSITE_TEST_PWD:-fallback}":   "s3cret",
		"${WEBSITE_TEST_EMPTY:-fallback}": "fallback",
		"${WEBSITE_TEST_MISSING:-a:b}":    "a:b",
		"${WEBSITE_TEST_MISSING}":         "",
		"plain $NOT_EXPANDED":             "plain $NOT_EXPANDED",
	}
	for in, want := range cases {
		if got := ExpandEnv(in); got != want {
			t.Errorf("ExpandEnv(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseYAMLKeepsDefaults(t *testing.T) {
	t.Setenv("WEBSITE_TEST_PORT", "9090")
	type cfg struct {
		Port int    `yaml:"port"`
		Mode string `yaml:"mode"`
	}
	c := cfg{Port: 1, Mode: "debug"}
	if err := ParseYAML([]byte("port: ${WEBSITE_TEST_PORT}\n"), &c); err != nil {
		t.Fatal(err)
	}
	if c.Port != 9090 || c.Mode != "debug" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestDuration(t *testing.T) {
	if Duration("5s", time.Second) != 5*time.Second {
		t.Fatal("expected 5s")
	}
	if Duration("", 3*time.Second) != 3*time.Second {
		t.Fatal("expected fallback")
	}
	if Duration("bad", 3*time.Second) != 3*time.Second {
		t.Fatal("expected fallback on invalid")
	}
}

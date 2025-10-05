package config

import "testing"

func TestLoadApp(t *testing.T) {
	cfg, err := LoadApp()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Anonymize {
		t.Error("anonymize should be true by default")
	}
}

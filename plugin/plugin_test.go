package main

import "testing"

func TestNew(t *testing.T) {
	for _, conf := range []any{nil, map[string]any{"extra_words": []string{"pin"}, "sensitive_only": true}} {
		checks, err := New(conf)
		if err != nil || len(checks) != 1 || checks[0].Name != "loglinter" {
			t.Fatalf("New(%v): %v, %v", conf, checks, err)
		}
	}
	if _, err := New(map[string]bool{"sensitive_oly": true}); err == nil {
		t.Fatal("unknown setting")
	}
}

package analyzer

import (
	"strings"
	"testing"
)

func TestReadConfig(t *testing.T) {
	for _, data := range []string{
		"unknown: true",
		"sensitive_only: true\nsensitive_only: false",
		"sensitive_only: true\n---\nextra_words: [pin]",
		"extra_words: ['']",
		"extra_words: [api_key]",
	} {
		if _, err := ReadConfig(strings.NewReader(data)); err == nil {
			t.Errorf("accepted %q", data)
		}
	}

	config, err := ReadConfig(strings.NewReader("extra_words: [PIN]"))
	if err != nil {
		t.Fatal(err)
	}
	if !config.containsSensitiveData("cardPin") || !config.containsSensitiveData("token") ||
		config.containsSensitiveData("pinwheel") || (Config{}).containsSensitiveData("pin") {
		t.Fatal("configured words must extend only this analyzer's dictionary")
	}
}

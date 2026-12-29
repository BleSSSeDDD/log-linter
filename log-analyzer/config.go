package analyzer

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

type Config struct {
	SensitiveOnly bool     `yaml:"sensitive_only"`
	ExtraWords    []string `yaml:"extra_words"`
}

func ReadConfig(r io.Reader) (Config, error) {
	var config Config
	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return Config{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Config{}, fmt.Errorf("ожидался один YAML-документ")
	}
	for i, word := range config.ExtraWords {
		if word == "" || strings.IndexFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) >= 0 {
			return Config{}, fmt.Errorf("extra_words[%d] должно быть одним словом", i)
		}
		config.ExtraWords[i] = strings.ToLower(word)
	}
	return config, nil
}

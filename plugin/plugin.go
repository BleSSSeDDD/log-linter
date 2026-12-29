package main

import (
	"bytes"

	analyzer "github.com/BleSSSeDDD/log-linter/log-analyzer"
	"golang.org/x/tools/go/analysis"
	"gopkg.in/yaml.v3"
)

func New(conf any) ([]*analysis.Analyzer, error) {
	var config analyzer.Config
	if conf != nil {
		data, err := yaml.Marshal(conf)
		if err != nil {
			return nil, err
		}
		config, err = analyzer.ReadConfig(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
	}
	return []*analysis.Analyzer{analyzer.New(config)}, nil
}

package main

import (
	"flag"
	"os"

	analyzer "github.com/BleSSSeDDD/log-linter/log-analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	check := analyzer.New(analyzer.Config{})
	flag.Func("config", "путь к YAML-конфигурации", func(path string) error {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		config, err := analyzer.ReadConfig(file)
		if err != nil {
			return err
		}
		check.Run = analyzer.New(config).Run
		return nil
	})
	singlechecker.Main(check)
}

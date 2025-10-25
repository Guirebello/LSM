package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	ScriptsDir string
}

func New() *Config {
	return &Config{
		ScriptsDir: "./scripts",
	}
}

func (c *Config) GetScriptsDir() string {
	return c.ScriptsDir
}

func (c *Config) EnsureScriptsDir() error {
	return os.MkdirAll(c.ScriptsDir, 0755)
}

func (c *Config) GetScriptFiles() ([]string, error) {
	var scripts []string

	err := filepath.Walk(c.ScriptsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".sh" {
			scripts = append(scripts, path)
		}

		return nil
	})

	return scripts, err
}


package internal

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Command struct {
	Name        string `yaml:"name"`
	Command     string `yaml:"command"`
	Description string `yaml:"description"`
}

type Config struct {
	Commands []Command `yaml:"commands"`
}

func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %w", err)
	}
	return filepath.Join(home, ".config", "termenu", "config.yml"), nil
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if len(cfg.Commands) == 0 {
		return nil, fmt.Errorf("config has no commands")
	}
	for i, c := range cfg.Commands {
		if c.Name == "" || c.Command == "" {
			return nil, fmt.Errorf("command %d: name and command required", i)
		}
	}
	return &cfg, nil
}

func InitConfig(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	cfg := Config{
		Commands: []Command{
			{Name: "Update system", Command: "brew update && brew upgrade", Description: "Update all Homebrew packages"},
			{Name: "Git status", Command: "git status", Description: "Show working tree status"},
			{Name: "List files", Command: "ls -la", Description: "List all files in current directory"},
			{Name: "Docker ps", Command: "docker ps", Description: "List running containers"},
		},
	}
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}
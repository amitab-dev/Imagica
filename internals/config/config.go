package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/amitab-dev/imagica/internals/logger"
	"github.com/pelletier/go-toml/v2"
)

func NewConfig(path string) *Config {
	if path == "." {
		path = configFileName
	}

	if _, err := os.Stat(path); err != nil && errors.Is(err, os.ErrNotExist) {
		logger.Warn(fmt.Sprintf("config path not found: %s", path))
		return nil
	}

	cfg, err := loadConfig(path)
	if err != nil {
		logger.Warn(fmt.Sprint(err))
		return nil
	}
	
	return cfg
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Warn("error reading the file")
		return nil, err
	}

	var cfg Config

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

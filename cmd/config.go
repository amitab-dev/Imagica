package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/amitab-dev/imagica/internals/logger"
	"github.com/pelletier/go-toml/v2"
)

const configFileName = "config.toml"

type Config struct {
	App struct {
		Port int `toml:"port"`
	} `toml:"app"`

	Database struct {
		Url      string `toml:"url"`
		Host     string `toml:"host"`
		Port     int    `toml:"port"`
		Username string `toml:"username"`
		Password string `toml:"password"`
		Database string `toml:"database"`
	} `toml:"db"`
}

func newConfig(path string) *Config {
	if path == "." {
		path = configFileName
	}

	if _, err := os.Stat(path); err != nil && errors.Is(err, os.ErrNotExist) {
		logger.Fatal("configuration file not found")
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

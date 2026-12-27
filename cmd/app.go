package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os/exec"

	"github.com/amitab-dev/imagica/internals/logger"
)

type App struct {
	dev        bool
	configPath string
	db         *sql.DB
}

func initApp() *App {
	dev := flag.Bool("d", false, "Development mode")
	configPath := flag.String("c", ".", "Config file path")

	flag.Parse()

	// Default mode is production mode (can use -d to enable dev mode)

	if *dev {
		logger.Info("starting application in development mode")
	} else {
		logger.Info("starting application in prodution mode")
	}

	return &App{
		dev:        *dev,
		configPath: *configPath,
	}
}

func (app *App) startDB() {
	if app.dev {
		logger.Info("starting local database")
		cmd := exec.Command("docker", "compose", "up", "-d")
		out, err := cmd.CombinedOutput()
		logger.Info(string(out))

		if err != nil {
			logger.Warn("is docker running ??")
			logger.Fatal(fmt.Sprintf("Docker : %v", err))
		}
	}
}

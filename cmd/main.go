package main

import (
	"fmt"
	"github.com/amitab-dev/imagica/internals/logger"
)

func main() {
	app := initApp()

	// The usage of -d flag enbles the dev mode which starts the local database
	if app.dev {
		app.startDB()
	}
	
	cfg := newConfig(app.configPath)
	if err := app.connectPG(cfg.Database.Url); err != nil {
		logger.Info(fmt.Sprint(err))
	}
}

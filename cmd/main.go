package main

import (
	"fmt"
	"time"

	"github.com/amitab-dev/imagica/internals/logger"
)

func main() {
	app := initApp()

	// The usage of -d flag enbles the dev mode which starts the local database
	if app.dev {
		app.startDB()
	}
	
	cfg := newConfig(app.configPath)

	// Making the application wait for 10s while postgres complete the health check
	time.Sleep(5 * time.Second)
	
	if err := app.connectPG(cfg.Database.Url); err != nil {
		logger.Info(fmt.Sprint(err))
	}
}

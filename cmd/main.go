package main

import (
	"flag"
	"fmt"
	"os/exec"

	"github.com/amitab-dev/imagica/internals/config"
	"github.com/amitab-dev/imagica/internals/logger"
)

func main() {
	dev := flag.Bool("dev", false, "Development mode")
	prod := flag.Bool("prod", false, "Production mode")
	confPath := flag.String("conf", ".", "Config file path")

	flag.Parse()

	if *dev && *prod {
		logger.Fatal("Conflict: expected one argument, found two")
	}

	if !*dev && !*prod {
		logger.Fatal("Error: expected one argument, found zero")
	}

	if *dev {
		logger.Info("starting local database")
		cmd := exec.Command("docker", "compose", "up", "-d")
		out, err := cmd.CombinedOutput()
		logger.Info(string(out))

		if err != nil {
			logger.Warn("is docker running ??")
			logger.Fatal(fmt.Sprintf("docker %v", err))
		}
	}

	if *prod {
		cfg := config.NewConfig(*confPath)
		fmt.Printf("%d\n", cfg.App.Port)
	}
}

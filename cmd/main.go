package main

import (
	"flag"
	"log"
	"os/exec"
)

func main() {
	dev := flag.Bool("dev", false, "Development mode")
	prod := flag.Bool("prod", false, "Production mode")
	flag.String("conf", ".", "Config file")

	flag.Parse()

	if *dev && *prod {
		log.Fatalf("mode conflict: dev and prod cannot be used together")
	}

	if *dev {
		log.Println("starting local database")
		cmd := exec.Command("docker", "compose", "up", "-d")
		out, err := cmd.CombinedOutput()
		log.Print(string(out))
		
		if err != nil {
			log.Fatalf("docker compose failed: %v", err)
		}
	}

	if *prod {
		
	}

}

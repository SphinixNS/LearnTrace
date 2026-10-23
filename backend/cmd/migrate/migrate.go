package main

import (
	"log"
	"os"

	"backend/internal/config"
	"backend/internal/database"

	"github.com/laijunbin/go-migrate/cmd"
)

func main() {
	cfg := config.Load()
	if err := database.Configure(cfg); err != nil {
		log.Fatal(err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "fresh":
			if err := database.Fresh(cfg); err != nil {
				log.Fatal(err)
			}
			return
		case "seed":
			if err := database.Seed(cfg); err != nil {
				log.Fatal(err)
			}
			return
		}
	}

	cmd.Execute()
}

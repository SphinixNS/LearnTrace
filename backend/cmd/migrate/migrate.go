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
			// `fresh` menghapus seluruh tabel, jadi di luar development harus
			// disengaja lewat `go run ./cmd/migrate fresh --force`.
			if err := database.Fresh(cfg, hasForceFlag(os.Args[2:])); err != nil {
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

// hasForceFlag mencari penanda --force di antara argumen perintah.
func hasForceFlag(args []string) bool {
	for _, arg := range args {
		if arg == "--force" || arg == "-force" {
			return true
		}
	}
	return false
}

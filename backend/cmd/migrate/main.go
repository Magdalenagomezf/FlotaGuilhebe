// Command migrate applies the database migrations embedded in the binary.
//
// Usage: go run ./cmd/migrate [up|down|status|version|redo|reset]
// The target database is read from DATABASE_URL.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/config"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/database"
)

func main() {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := database.RunGoose(context.Background(), cfg.DatabaseURL, command, os.Args[min(2, len(os.Args)):]...); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

package main

import (
	"log"

	"shoestore/config"
	"shoestore/internal/app"
)

func main() {
	if err := app.Migrate(config.New().DSN); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"shoestore/config"
	"shoestore/internal/app"
)

func main() {
	app.Run(config.New())
}

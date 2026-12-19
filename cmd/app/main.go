// Command app is the desktop application of the "Обувь" shop.
package main

import (
	"shoestore/config"
	"shoestore/internal/app"
)

func main() {
	app.Run(config.New())
}

package main

import "mererem/internal/app"

func main() {
	cfg := app.LoadConfig()
	app.Run(cfg)
}

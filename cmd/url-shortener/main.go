package main

import (
	"fmt"
	"url-shortener/internal/config"
)

func main() {
	// TODO: init config, clean env
	cfg := config.MustLoad()

	// TODO: init logger: slog

	// TODO: init storage: sqlite

	// TODO: init router: chi, "chi render"

	// TODO: run server
}

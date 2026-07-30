package main

import (
	"log"

	"github.com/devanshmodi09/Ringpost/internal/env"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
	}

	app := &application{
		config: cfg,
	}
	log.Fatal(app.run(app.mount()))

}

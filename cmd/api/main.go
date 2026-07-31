package main

import (
	"log"

	"github.com/devanshmodi09/Ringpost/internal/env"
	"github.com/devanshmodi09/Ringpost/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on system environment")
	}

	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
	}

	store := store.NewStorage(nil)
	app := &application{
		config: cfg,
		store:store,

	}
	log.Fatal(app.run(app.mount()))

}

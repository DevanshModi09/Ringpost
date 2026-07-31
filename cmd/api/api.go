package main

import (
	"net/http"
	"time"

	"github.com/devanshmodi09/Ringpost/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config config
	store store.Storage
}

type config struct {
	addr string
}

func (app *application) mount() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/home", func(w http.ResponseWriter, r *http.Request) {
			app.store.Posts.Create(nil,nil)
			w.Write([]byte("Hello, world!"))
		})
	})
	
	return r
}

func (app *application) run(mux *chi.Mux) error {
	srv := http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
	}
	
	return srv.ListenAndServe()
}

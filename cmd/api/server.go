package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func (app *application) serve() error {
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,      // TODO: Environment variable
		ReadTimeout:  10 * time.Second, // TODO: Environment variable
		WriteTimeout: 30 * time.Second, // TODO: Environment variable
	}

	log.Printf("Starting server on port: %d", app.port)

	return server.ListenAndServe()
}

package main

import (
	"fmt"
	"net/http"
)

// createMovieHandler handles the "POST /v1/movies" request
func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Creating a new movie")
}

// showMovieHandler handles the "GET /v1/movies/:id" request,
func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {
	// httprouter.ParamsFromContext returns a slice, and ps.ByName returns a string, hence we have to do an integer convertion
	id, err := app.readIDParam(r)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Accessing %d movie", id)
}

package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

// createMovieHandler handles the "POST /v1/movies" request
func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Creating a new movie")
}

// showMovieHandler handles the "GET /v1/movies/:id" request,
func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {
	ps := httprouter.ParamsFromContext(r.Context())
	// We have to do an integer convertion
	id, err := strconv.Atoi(ps.ByName("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Accessing %d movie", id)
}

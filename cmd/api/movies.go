package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Starbhein/Greenlight-Starbhein/internal/data"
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
	movie := data.Movie{
		ID:        1,
		CreatedAt: time.Now(),
		Title:     "papus de alejandria 2",
		Runtime:   202,
		Genres:    []string{"drama", "war", "action"},
		Version:   1,
	}
	err = app.writeJson(w, http.StatusOK, movie, nil)
	if err != nil {
		app.logger.Error(err.Error())
		http.Error(w, "The server encountered a problem and couldnt process your request", http.StatusInternalServerError)

	}
}

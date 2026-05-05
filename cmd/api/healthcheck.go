package main

import (
	"net/http"
)

// Declaring an http handler which writes a plain-text response with information about the app status,
// operating environment and version
func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":      "available",
		"environment": app.config.env,
		"version":     version,
	}
	err := app.writeJson(w, http.StatusOK, data, nil)
	if err != nil {
		app.logger.Error(err.Error())
		http.Error(w, "The server encountered a problem and couldn't process your request", http.StatusInternalServerError)
	}
}

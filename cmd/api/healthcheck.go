package main

import (
	"fmt"
	"net/http"
)

// Declaring an http handler which writes a plain-text response with information about the app status,
// operating environment and version
func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	jssonR := `{"status": "available", "environment": %q, "version": %q}`
	jssonR = fmt.Sprintf(jssonR, app.config.env, version)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(jssonR))
}

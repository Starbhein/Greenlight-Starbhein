package main

import (
	"fmt"
	"net/http"
)

// Declaring an http handler which writes a plain-text response with information about the app status,
// operating environment and version
func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "status: available")
	fmt.Fprintf(w, "Environment %s\n", app.config.env)
	fmt.Fprintf(w, "Version: %s\n", version)
}

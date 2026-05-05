package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type envelope map[string]interface{}

func (app *application) readIDParam(r *http.Request) (int, error) {
	ps := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(ps.ByName("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}
	return id, nil
}

func (app *application) writeJson(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	// Once you pass the data of any type to the json.Marshal function, the function returns a byte slice []byte, and an error in case
	// something went wrong
	jsonR, err := json.Marshal(data) // We decided to use json.Marshal instead of json.MarshalIndent to not lose performance
	if err != nil {
		return err
	}

	jsonR = append(jsonR, '\n')
	for k, v := range headers {
		for _, value := range v {
			w.Header().Set(k, value)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(jsonR))
	return nil
}

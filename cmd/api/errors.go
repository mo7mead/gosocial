package main

import (
	"log"
	"net/http"
)

func (app *application) internalserverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("internal server error: %s path: %s", r.Method, r.URL.Path, err)
	writeJSONError(w, http.StatusInternalServerError, "the server encounterd a problem")
}

// StatusBadRequest

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("bad request error: %s path: %s", r.Method, r.URL.Path, err)
	writeJSONError(w, http.StatusBadRequest, err.Error())
}

// Not found response 

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Not Found Response error: %s path: %s", r.Method, r.URL.Path, err)
	writeJSONError(w, http.StatusNotFound, "Not found error ")
}
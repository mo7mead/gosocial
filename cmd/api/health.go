package main

import "net/http"

func (app *application) healthChackHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))

}

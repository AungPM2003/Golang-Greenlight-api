package main

import (
	"fmt"
	"net/http"
)

func (app *application) logError(err error) {
	app.logger.Println(err)
}

func (app *application) errorJSONResponse(w http.ResponseWriter, status int, r *http.Request, message interface{}) {
	env := envelope{"error": message}

	//since we want an error for api in json format
	err := app.writeJSON(w, status, env, nil)
	if err != nil {
		app.logError(err)
		w.WriteHeader(500)
	}
}

// <--- Internal Server Response --->
func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logError(err)
	message := "The server encounterd a problem and could not process your request"
	app.errorJSONResponse(w, http.StatusInternalServerError, r, message)
}

// <--- Not Found Response --->
func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "The request resource could not be found."
	app.errorJSONResponse(w, http.StatusNotFound, r, message)
}

// <--- Method Not allow Response --->
func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("The %s method is not supported for this resource", r.Method)
	app.errorJSONResponse(w, http.StatusMethodNotAllowed, r, message)
}

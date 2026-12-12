package main

import (
	"fmt"
	"net/http"
	"time"

	"greenlight.aung.net/internal/data"
)

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "create a new movie")
}

// Add a showMovieHandler for the "GET /v1/movies/:id" endpoint. For now, we retrieve
// the interpolated "id" parameter from the current URL and include it in a placeholder
// response.
func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {

	//getting the id from the created readIDParams helper
	// id, err := app.readIDParam(r)
	// if err != nil {
	// 	http.NotFound(w, r)
	// 	return
	// }

	movie := data.Movies{
		ID:        1,
		CreatedAt: time.Now(),
		Title:     "Hello",
		Runtime:   45,
		Genres:    []string{"horror"},
		Version:   1,
	}
	err := app.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil)
	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The internal server error", http.StatusInternalServerError)
	}

}

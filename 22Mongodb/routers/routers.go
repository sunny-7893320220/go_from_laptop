package routers

import (
	"Monfodb/controllers"
	"Monfodb/handlers"

	"github.com/gorilla/mux"
)

func Router(moviesHandlers *handlers.MoviesHandlers) *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/api/movies", controllers.GetAllMovies).Methods("GET")
	router.HandleFunc("/api/movies", controllers.CreateMovie).Methods("POST")
	router.HandleFunc("/api/movies/{id}", controllers.MarkAsWatched).Methods("PUT")
	router.HandleFunc("/api/movies/{id}", controllers.DeleteAMovie).Methods("DELETE")
	router.HandleFunc("/api/movies", controllers.DeleteAllMovies).Methods("DELETE")
	router.HandleFunc("/api/movies/printonlymovies", controllers.Printonlymovies).Methods("GET")
	router.HandleFunc("/api/movies/Getbyid/{id}", controllers.Getbyid).Methods("GET")
	router.HandleFunc("/api/movies/printbyid", controllers.Printbyid).Methods("GET")
	router.HandleFunc("/api/new-movies", moviesHandlers.GetAllMovies).Methods("GET")
	router.HandleFunc("/api/insert", moviesHandlers.CreateMovie).Methods("POST")
	router.HandleFunc("/api/UpdateOneMovie/{id}", moviesHandlers.UpdateOneMovie).Methods("PUT")
	router.HandleFunc("/api/DeleteOneMovies/{id}", moviesHandlers.DeleteOneMovies).Methods("DELETE")
	router.HandleFunc("/api/DeleteAllMovies", moviesHandlers.DeleteAllMovies).Methods("DELETE")
	router.HandleFunc("/api/Getbyid/{id}", moviesHandlers.Getbyid).Methods("GET")
	router.HandleFunc("/api/PrintonlyID", moviesHandlers.PrintonlyID).Methods("GET")
	router.HandleFunc("/api/Printonlymovies", moviesHandlers.Printonlymovies).Methods("GET")

	return router
}

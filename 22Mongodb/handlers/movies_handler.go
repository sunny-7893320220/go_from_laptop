package handlers

import (
	"Monfodb/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type MoviesSvc interface {
	GetAllMovies() map[string]any
	InsertOneMovie(movie models.Netfix) *models.Netfix
	UpdateOneMovie(movieID string)
	DeleteOneMovies(movieID string)
	DeleteAllMovies()
	Getbyid(movieID string) map[string]any
	PrintonlyID() []string
	Printonlymovies() []string
}

type MoviesHandlers struct {
	svc MoviesSvc
}

func NewMoviesHandlers(service MoviesSvc) *MoviesHandlers {
	return &MoviesHandlers{
		svc: service,
	}
}

func (h *MoviesHandlers) GetAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	allMovies := h.svc.GetAllMovies()
	json.NewEncoder(w).Encode(allMovies)
}
func (h *MoviesHandlers) CreateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var movie models.Netfix
	_ = json.NewDecoder(r.Body).Decode(&movie)
	h.svc.InsertOneMovie(movie)
	json.NewEncoder(w).Encode(movie)
}
func (h *MoviesHandlers) UpdateOneMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	h.svc.UpdateOneMovie(params["id"])
	json.NewEncoder(w).Encode("Movie marked as watched")
}

func (h *MoviesHandlers) DeleteOneMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	Params := mux.Vars(r)
	h.svc.DeleteOneMovies(Params["id"])
	json.NewEncoder(w).Encode("Movie deleted successfully")
}
func (h *MoviesHandlers) DeleteAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	h.svc.DeleteAllMovies()
	json.NewEncoder(w).Encode("All movies deleted successfully")
}

func (h *MoviesHandlers) Getbyid(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	movie := h.svc.Getbyid(params["id"])
	json.NewEncoder(w).Encode(&movie)
}
func (h *MoviesHandlers) PrintonlyID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.svc.PrintonlyID())
}
func (h *MoviesHandlers) Printonlymovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.svc.Printonlymovies())
}

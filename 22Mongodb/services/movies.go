package services

import (
	"Monfodb/models"
)

type MoviesRepo interface {
	GetAllMovies() map[string]any
	InsertOneMovie(movie models.Netfix) *models.Netfix
	UpdateOneMovie(movieID string)
	DeleteOneMovies(movieID string)
	DeleteAllMovies()
	Getbyid(movieID string) map[string]any
	PrintonlyID() []string
	Printonlymovies() []string
}

type MoviesService struct {
	repo MoviesRepo
}

func NewMoviesService(repository MoviesRepo) *MoviesService {
	return &MoviesService{repo: repository}
}

func (s *MoviesService) GetAllMovies() map[string]any {
	return s.repo.GetAllMovies()
}

func (s *MoviesService) InsertOneMovie(movie models.Netfix) *models.Netfix {
	return s.repo.InsertOneMovie(movie)
}
func (s *MoviesService) UpdateOneMovie(movieID string) {
	s.repo.UpdateOneMovie(movieID)
}
func (s *MoviesService) DeleteOneMovies(movieID string) {
	s.repo.DeleteOneMovies(movieID)
}
func (s *MoviesService) DeleteAllMovies() {
	s.repo.DeleteAllMovies()
}
func (s *MoviesService) Getbyid(movieID string) map[string]any {
	return s.repo.Getbyid(movieID)
}
func (s *MoviesService) PrintonlyID() []string {
	return s.repo.PrintonlyID()
}
func (s *MoviesService) Printonlymovies() []string {
	return s.repo.Printonlymovies()
}

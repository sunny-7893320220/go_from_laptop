package main

import (
	"Monfodb/handlers"
	"Monfodb/repositories/mongodb"
	"Monfodb/routers"
	"Monfodb/services"
	"context"
	"fmt"
	"log"
	"net/http"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	fmt.Println("MongoDB API")
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")

	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	moviesRepo := mongodb.NewMovieRepository(client)
	moviesSvc := services.NewMoviesService(moviesRepo)
	moviesHandler := handlers.NewMoviesHandlers(moviesSvc)
	r := routers.Router(moviesHandler)
	http.ListenAndServe(":8080", r)
}

package mongodb

import (
	"Monfodb/models"
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MovieRepository struct {
	client *mongo.Client
}

func NewMovieRepository(client *mongo.Client) *MovieRepository {
	var movieRepo MovieRepository
	movieRepo.client = client
	return &movieRepo
}

func (m *MovieRepository) GetAllMovies() map[string]any {
	collection := m.client.Database("netflix").Collection("watchlist")
	cursor, err := collection.Find(context.Background(), bson.D{{}})
	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(context.Background())
	var movies []bson.M //here we are declering a slice of bson.M format
	for cursor.Next(context.Background()) {
		var movie bson.M
		err := cursor.Decode(&movie)
		if err != nil {
			log.Fatal(err)
		}
		movies = append(movies, movie)
	}
	return bson.M{"movies": movies} //returning the slice of bson.M format
}

func (m *MovieRepository) InsertOneMovie(movie models.Netfix) *models.Netfix {
	collection := m.client.Database("netflix").Collection("watchlist")
	inserted, err := collection.InsertOne(context.Background(), movie)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted one movie in DB with ID:", inserted.InsertedID)
	movie.ID = inserted.InsertedID.(primitive.ObjectID)
	return &movie
}

func (m *MovieRepository) UpdateOneMovie(movieID string) {
	collection := m.client.Database("netflix").Collection("watchlist")
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"watched": true}}
	result, err := collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Matched count:", result.ModifiedCount)
}
func (m *MovieRepository) DeleteOneMovies(movieID string) {
	collection := m.client.Database("netflix").Collection("watchlist")
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	result, err := collection.DeleteOne(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted one movie with ID:", result.DeletedCount)
}
func (m *MovieRepository) DeleteAllMovies() {
	collection := m.client.Database("netflix").Collection("watchlist")
	result, err := collection.DeleteMany(context.Background(), bson.D{{}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted all movies with ID:", result.DeletedCount)
}
func (m *MovieRepository) Getbyid(movieID string) map[string]any {
	collection := m.client.Database("netflix").Collection("watchlist")
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	var result bson.M
	err := collection.FindOne(context.Background(), filter).Decode(&result)
	if err != nil {
		log.Fatal(err)
	}
	return result
}
func (m *MovieRepository) PrintonlyID() []string {
	collection := m.client.Database("netflix").Collection("watchlist")
	cursor, err := collection.Find(context.Background(), bson.D{{}},
		options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		log.Fatal(err)
	}

	defer cursor.Close(context.Background())
	var movieid []string
	for cursor.Next(context.Background()) {
		var movie bson.M
		err := cursor.Decode(&movie)
		if err != nil {
			log.Fatal(err)
		}
		if name, ok := movie["_id"].(primitive.ObjectID); ok {
			movieid = append(movieid, name.Hex())
		}
	}
	return movieid
}
func (m *MovieRepository) Printonlymovies() []string {
	collection := m.client.Database("netflix").Collection("watchlist")
	cursor, err := collection.Find(context.Background(), bson.D{{}},
		options.Find().SetProjection(bson.M{"movie": 1, "_id": 0}))
	if err != nil {
		log.Fatal(err)
	}

	defer cursor.Close(context.Background())
	var movieNames []string
	for cursor.Next(context.Background()) {
		var movie bson.M
		err := cursor.Decode(&movie)
		if err != nil {
			log.Fatal(err)
		}
		if name, ok := movie["movie"].(string); ok {
			movieNames = append(movieNames, name)
		}
	}
	return movieNames
}

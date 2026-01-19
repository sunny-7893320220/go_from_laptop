package controllers

import (
	"Monfodb/models"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const connectionString = "mongodb://admin:admin@host.docker.internal:27017"
const dbName = "netflix"
const colName = "watchlist"

var collection *mongo.Collection

func init() {

	clientOptions := options.Client().ApplyURI(connectionString)

	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("MongoDB connection successful")
	collection = client.Database(dbName).Collection(colName)

	fmt.Println("Collection instance is ready")
}

func insertOneMovie(movie models.Netfix) {
	inserted, err := collection.InsertOne(context.Background(), movie)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted one movie in DB with ID:", inserted.InsertedID)
}

func updateOneMovie(movieID string) {
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"watched": true}}
	result, err := collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Matched count:", result.ModifiedCount)
}

func deleteOneMovie(movieID string) {
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	result, err := collection.DeleteOne(context.Background(), filter)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted one movie with ID:", result.DeletedCount)

}

func getbyid(movieID string) bson.M {
	id, _ := primitive.ObjectIDFromHex(movieID)
	filter := bson.M{"_id": id}
	var result bson.M
	err := collection.FindOne(context.Background(), filter).Decode(&result)
	if err != nil {
		log.Fatal(err)
	}
	return result

}
func deleteAllMovies() {
	result, err := collection.DeleteMany(context.Background(), bson.D{{}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Deleted all movies with ID:", result.DeletedCount)
}

func getAllMovies() bson.M {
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
	// return bson.M{"movies": []bson.M{}} // returning an empty slice of bson.M format
}

func printonlymovies() []string {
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

func printonlyID() []string {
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

// till now this all are the helpers functions only

func GetAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	allMovies := getAllMovies()
	json.NewEncoder(w).Encode(allMovies)
}

func CreateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var movie models.Netfix
	_ = json.NewDecoder(r.Body).Decode(&movie)
	insertOneMovie(movie)
	json.NewEncoder(w).Encode(movie)
}

func MarkAsWatched(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	Params := mux.Vars(r)
	updateOneMovie(Params["id"])
	json.NewEncoder(w).Encode("Movie marked as watched")
}

func DeleteAMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	Params := mux.Vars(r)
	deleteOneMovie(Params["id"])
	json.NewEncoder(w).Encode("Movie deleted successfully")
}

func DeleteAllMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	deleteAllMovies()
	json.NewEncoder(w).Encode("All movies deleted successfully")
}

func Printonlymovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	printonlymovies()
	json.NewEncoder(w).Encode(printonlymovies())
}
func Getbyid(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	movie := getbyid(params["id"])
	json.NewEncoder(w).Encode(movie)
}

func Printbyid(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	printonlyID()
	json.NewEncoder(w).Encode(printonlyID())
}

package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseID    string  `json:"course_id"`
	CourseName  string  `json:"course_name"`
	CoursePrice string  `json:"course_price"`
	Author      *Author `json:"author"`
}

type Author struct {
	FullName string `json:"full_name"`
	Website  string `json:"website"`
}

func (a *Course) IsEmpty() bool {
	// return a.CourseID == "" && a.CourseName == ""
	return a.CourseName == ""

}

var courses []Course

func main() {
	// fmt.Println("Hello, World!")
	// fmt.Println("This is a test of the 21API.")
	r := mux.NewRouter()
	r.HandleFunc("/", serveHome)
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/courses/{id}", getoneCourse).Methods("GET")
	r.HandleFunc("/courses", createOneCourse).Methods("POST")
	r.HandleFunc("/courses/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/courses/{id}", deleteOneCourse).Methods("DELETE")
	courses = append(courses, Course{"1", "reactjs", "299", &Author{"John Doe", "johndoe.com"}})

	fmt.Println("Starting server at port 8080...")
	http.ListenAndServe(":8080", r)
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to the 21API</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getoneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, course := range courses {
		if course.CourseID == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No course found with that ID")
	return
}

// if no data is passed in the body, return an error
func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")
	if r.Body == nil { // if no data is inputed in the body
		json.NewEncoder(w).Encode("Please send a request body")
		return
	}
	// what if the data is we got "{ }"
	var course Course
	_ = json.NewDecoder(r.Body).Decode(&course)
	if course.IsEmpty() { // here IsEmpty() will check if the course is empty and it is function
		json.NewEncoder(w).Encode("No data found")
		return
	}

	rand.Seed(time.Now().UnixNano())
	course.CourseID = strconv.Itoa(rand.Intn(100)) // mock ID
	courses = append(courses, course)
	json.NewEncoder(w).Encode(course)
	return
}

// update the course
func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	var course Course
	for index, coures := range courses {
		if coures.CourseID == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)
			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseID = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(&course)
			return
		}
	}
}

// delete the course
func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one course")
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for index, course := range courses {
		if course.CourseID == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)
			json.NewEncoder(w).Encode("Course deleted successfully")
			return
		}

	}
}

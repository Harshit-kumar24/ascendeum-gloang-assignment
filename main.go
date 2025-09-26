package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Harshit-kumar24/conc-test/models"
	"github.com/Harshit-kumar24/conc-test/service"
)

// global channel to recieve the user request
var userAnswerChan chan models.User

func main() {

	userAnswerChan = make(chan models.User, 1000)

	http.HandleFunc("/", handler)
	http.HandleFunc("/submit", submitUserAnswer)
	http.HandleFunc("/mock", MockUserEngineRequest)

	fmt.Println("Server is listening on port 8080...")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintf(w, "Hello from your Go backend!")
	if err != nil {
		fmt.Printf("Error writing response: %v\n", err)
	}
}

func MockUserEngineRequest(w http.ResponseWriter, r *http.Request) {
	service.MockUserEngine()

	time.Sleep(10 * time.Second)
	go func() {
		for val := range userAnswerChan {
			fmt.Println("THE FINAL WINNER IS USER WITH ID: ", val.UserId, " answer: ", val.Answer)
			break
		}
	}()

	time.Sleep(5 * time.Second)

	fmt.Fprintf(w, "MockUserEngine function has been executed.\n")
}

func submitUserAnswer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var recievedUser models.User
	err := json.NewDecoder(r.Body).Decode(&recievedUser)
	defer r.Body.Close()

	
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	fmt.Println("THE RECEIVED USER IS:", recievedUser)
	userAnswerChan <- recievedUser

	if err := json.NewEncoder(w).Encode(recievedUser); err != nil {
		http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		return
	}
}

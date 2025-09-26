package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"

	"github.com/Harshit-kumar24/conc-test/models"
)

const postEndpoint = "http://localhost:8080/submit"

var myGlobalArray [1000]int

func MockUserEngine() {

	var wg sync.WaitGroup
	totalRequests := 1000

	wg.Add(totalRequests)
	//making 1000 requests
	for i := 0; i < totalRequests; i++ {
		user := models.User{
			UserId:   rand.Intn(10),
			Username: fmt.Sprintf("random-user-%d", i),
			Answer:   "YES",
		}
		if user.Answer == "YES" {
			myGlobalArray[i] = i
			go makePostRequest(&wg, user, i)
		}
	}
}

func makePostRequest(wg *sync.WaitGroup, user models.User, id int) {
	defer wg.Done()

	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Printf("Error marshaling JSON for ID %d: %v", id, err)
		return
	}

	resp, err := http.Post(postEndpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error sending POST request for ID %d: %v", id, err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Received non-OK status code (%d) for ID %d", resp.StatusCode, id)
		return
	}

	log.Printf("Successfully sent POST request for ID: %d", id)
}

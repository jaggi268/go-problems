package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = []User{
	{ID: 1, Name: "Jaggi", Email: "jaggi@example.com"},
	{ID: 2, Name: "Rahul", Email: "rahul@example.com"},
	{ID: 3, Name: "Arun", Email: "arun@example.com"},
}

func GetUser(w http.ResponseWriter, r *http.Request) {

	// Get userId from URL
	userIDString := r.PathValue("userId")

	// Convert string to int
	userID, err := strconv.Atoi(userIDString)

	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Find user
	for _, user := range users {
		if user.ID == userID {

			// Set response content type
			w.Header().Set("Content-Type", "application/json")
			// Return JSON response
			json.NewEncoder(w).Encode(user)

			return
		}
	}

	// User not found
	http.Error(w, "User not found", http.StatusNotFound)
}

func main() {

	http.HandleFunc("/user/{userId}", GetUser)

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		panic(err)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// User structure
type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// In-memory user storage
var users = make(map[string]string)

// Signup API
func signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if user.Username == "" || user.Password == "" {
		http.Error(w, "Username & password required", http.StatusBadRequest)
		return
	}

	if _, exists := users[user.Username]; exists {
		http.Error(w, "User already exists", http.StatusBadRequest)
		return
	}

	users[user.Username] = user.Password

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Signup successful",
	})
}

// Login API
func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	password, exists := users[user.Username]
	if !exists || password != user.Password {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Login successful",
	})
}
func getUsers(w http.ResponseWriter, r *http.Request) {
	if len(users) == 0 {
		json.NewEncoder(w).Encode(map[string]string{
			"message": "No users found",
		})
		return
	}

	userList := []string{}

	for username := range users {
		userList = append(userList, username)
	}

	json.NewEncoder(w).Encode(userList)
}

func main() {
	http.HandleFunc("/signup", signup)
	http.HandleFunc("/login", login)
	http.HandleFunc("/getuser", getUsers)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

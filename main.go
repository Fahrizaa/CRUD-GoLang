package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Users struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users []Users

func main() {

	http.HandleFunc("/users", userHandler)

	fmt.Println("Server berjalan http://127.0.0.1:9000/users...")
	http.ListenAndServe(":9000", nil)
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getUsers(w, r)
	case "POST":
		createUser(w, r)
	case "DELETE":
		createUser(w, r)
	case "PUT":
		createUser(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var user Users
	json.NewDecoder(r.Body).Decode(&user)

	user.ID = len(users) + 1
	users = append(users, user)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func updateUser(w http.ResponseWriter, r *http.Request) {

	idString := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idString)

	var updatedUser Users
	json.NewDecoder(r.Body).Decode(&updatedUser)

	for i, user := range users {
		if user.ID == id {
			users[i].Name = updatedUser.Name
			users[i].Email = updatedUser.Email

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users[i])
			return
		}
	}
	http.Error(w, "User tidak ditemukan", http.StatusNotFound)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	idString := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idString)

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...) // Logika menghapus elemen slice
			fmt.Fprintf(w, "User dengan ID %d telah dihapus", id)
			return
		}
	}
	http.Error(w, "User tidak ditemukan", http.StatusNotFound)
}

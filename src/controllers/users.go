package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"auth-api/src/db"
	"auth-api/src/shared"

	"golang.org/x/crypto/bcrypt"
)

func GetUsersController(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(context.Background(), "SELECT uuid, name, email, password, created_at, updated_at FROM users")
	if err != nil {
		shared.LogError("Database error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Database error", Code: http.StatusInternalServerError})
		return
	}
	defer rows.Close()

	var users []db.User
	for rows.Next() {
		var u db.User
		if err := rows.Scan(&u.Uuid, &u.Name, &u.Email, &u.Password, &u.CreatedAt, &u.UpdatedAt); err != nil {
			shared.LogError("Scan error", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(shared.Response{Message: "Scan error", Code: http.StatusInternalServerError})
			return
		}
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(shared.Response{Message: "Users retrieved", Data: users, Code: http.StatusOK})
}

func CreateUserController(w http.ResponseWriter, r *http.Request) {
	var userData shared.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&userData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(shared.Response{Message: "Invalid request body", Code: http.StatusBadRequest})
		return
	}

	if userData.Name == "" || userData.Email == "" || userData.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(shared.Response{Message: "Name, email and password are required", Code: http.StatusBadRequest})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userData.Password), bcrypt.DefaultCost)
	if err != nil {
		shared.LogError("Hash error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Internal server error", Code: http.StatusInternalServerError})
		return
	}

	var newUser db.User
	err = db.DB.QueryRow(context.Background(),
		"INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING uuid, name, email, password, created_at, updated_at",
		userData.Name, userData.Email, string(hashedPassword),
	).Scan(&newUser.Uuid, &newUser.Name, &newUser.Email, &newUser.Password, &newUser.CreatedAt, &newUser.UpdatedAt)
	if err != nil {
		shared.LogError("Database error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Database error", Code: http.StatusInternalServerError})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(shared.Response{Message: "User created", Data: newUser, Code: http.StatusCreated})
}

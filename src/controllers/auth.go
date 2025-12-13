package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"auth-api/src/db"
	"auth-api/src/shared"

	"golang.org/x/crypto/bcrypt"
)

func LoginController(w http.ResponseWriter, r *http.Request) {
	var loginData shared.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(shared.Response{Message: "Invalid request body", Code: http.StatusBadRequest})
		return
	}

	user, err := db.DB.Query(context.Background(), "SELECT uuid, name, email, password, created_at, updated_at FROM users WHERE email = $1", loginData.Email)
	if err != nil {
		shared.LogError("Database error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Database error", Code: http.StatusInternalServerError})
		return
	}
	defer user.Close()

	var userObject db.User
	if user.Next() {
		if err := user.Scan(&userObject.Uuid, &userObject.Name, &userObject.Email, &userObject.Password, &userObject.CreatedAt, &userObject.UpdatedAt); err != nil {
			shared.LogError("Scan error", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(shared.Response{Message: "Scan error", Code: http.StatusInternalServerError})
			return
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(userObject.Password), []byte(loginData.Password))
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(shared.Response{Message: "Invalid credentials", Code: http.StatusUnauthorized})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(shared.Response{Message: "Login successful", Data: userObject, Code: http.StatusOK})
}

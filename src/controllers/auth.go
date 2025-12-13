package controllers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"auth-api/src/db"
	"auth-api/src/shared"

	"golang.org/x/crypto/bcrypt"
)

func generateMFACode() (plainCode string, hashedCode string, err error) {
	b := make([]byte, 3)
	rand.Read(b)
	code := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	plainCode = fmt.Sprintf("%06d", code%1000000)
	log.Printf("Generated MFA code: %s", plainCode)
	bytes, err := bcrypt.GenerateFromPassword([]byte(plainCode), 14)
	return plainCode, string(bytes), err
}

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

	// Generate MFA code
	plainCode, hashedCode, mfaErr := generateMFACode()
	if mfaErr != nil {
		shared.LogError("MFA code generation error", mfaErr)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Error generating MFA code", Code: http.StatusInternalServerError})
		return
	}
	validUntil := time.Now().Add(30 * time.Second)

	_, err = db.DB.Exec(context.Background(),
		"INSERT INTO mfa_keys (user_uuid, secret, valid_until) VALUES ($1, $2, $3)",
		userObject.Uuid, hashedCode, validUntil,
	)
	if err != nil {
		shared.LogError("MFA insert error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Error generating MFA code", Code: http.StatusInternalServerError})
		return
	}

	// Send MFA code via email
	emailErr := shared.SendEmail(shared.EmailParams{
		To:           []string{userObject.Email},
		Subject:      "Tu código de verificación",
		TemplatePath: "src/templates/emails/mfa-send.html",
		TemplateData: map[string]string{"Code": plainCode},
	})
	if emailErr != nil {
		shared.LogError("Email send error", emailErr)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Error sending MFA code", Code: http.StatusInternalServerError})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(shared.Response{
		Message: "MFA code sent to your email",
		Code:    http.StatusOK,
		Data: map[string]any{
			"user_uuid":   userObject.Uuid,
			"valid_until": validUntil,
		},
	})
}

func VerifyMFAController(w http.ResponseWriter, r *http.Request) {
	var verifyData shared.VerifyMFARequest
	if err := json.NewDecoder(r.Body).Decode(&verifyData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(shared.Response{Message: "Invalid request body", Code: http.StatusBadRequest})
		return
	}

	// Get the stored hash from DB (only valid, non-expired codes)
	rows, err := db.DB.Query(context.Background(),
		"SELECT secret FROM mfa_keys WHERE user_uuid = $1 AND valid_until > NOW() AND validated_at IS NULL ORDER BY created_at DESC LIMIT 1",
		verifyData.UserUuid,
	)
	if err != nil {
		shared.LogError("Database error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Database error", Code: http.StatusInternalServerError})
		return
	}
	defer rows.Close()

	if !rows.Next() {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(shared.Response{Message: "No valid MFA code found", Code: http.StatusUnauthorized})
		return
	}

	var storedHash string
	if err := rows.Scan(&storedHash); err != nil {
		shared.LogError("Scan error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(shared.Response{Message: "Scan error", Code: http.StatusInternalServerError})
		return
	}

	// Compare the provided code with the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(verifyData.Code)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(shared.Response{Message: "Invalid MFA code", Code: http.StatusUnauthorized})
		return
	}

	// Mark MFA code as used
	db.DB.Exec(context.Background(), "UPDATE mfa_keys SET validated_at = NOW() WHERE user_uuid = $1 AND validated_at IS NULL", verifyData.UserUuid)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(shared.Response{Message: "MFA verified successfully", Code: http.StatusOK})
}

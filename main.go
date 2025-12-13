package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"auth-api/src/controllers"
	"auth-api/src/db"
	"auth-api/src/shared"

	"github.com/gorilla/mux"
)

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Println(r.URL.Path, sw.statusCode, time.Since(start))
	})
}

func main() {
	db.InitDB()
	defer db.CloseDB()
	shared.InitEmailClient()

	router := mux.NewRouter()

	// Middlewares
	router.Use(LoggingMiddleware)

	// Init server message
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("Version: 1.0.0")
	fmt.Println(time.Now().Format(time.UnixDate))
	fmt.Println("Server started on: http://localhost:8080")
	fmt.Println(strings.Repeat("=", 50))

	// Routes
	router.HandleFunc("/users", controllers.GetUsersController).Methods("GET")
	router.HandleFunc("/users", controllers.CreateUserController).Methods("POST")
	router.HandleFunc("/login", controllers.LoginController).Methods("POST")
	router.HandleFunc("/verify-mfa", controllers.VerifyMFAController).Methods("POST")

	// Init server on port 8080
	http.ListenAndServe(":8080", router)
}

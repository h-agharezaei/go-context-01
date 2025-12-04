package main

import (
	"context"
	"fmt"
	"time"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/user", getUserHandler)
	fmt.Println("Starting server at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Handler
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	// Create a context with a timeout of 2 seconds
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// Simulate a long-running operation
	user, err := fetchUserData(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "User Data: %s", user)
}

// Simulated function to fetch user data
func fetchUserData(ctx context.Context) (string, error) {
	
	done := make(chan string, 1)
	
	go func() {
		// Simulate a delay
		time.Sleep(3 * time.Second) // Simulate a long operation
		done <- "John Doe"
	}()
	// Simulate a delay
	select {
	case result := <-done:
		// Operation completed successfully
		return result, nil
	case <-ctx.Done():
		return "", ctx.Err() // Return the context error if cancelled or timed out
	}
}
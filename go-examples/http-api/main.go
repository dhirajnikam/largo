// ============================================
// GO 1.25 HTTP API EXAMPLES
// ============================================
// Complete guide to HTTP client and server operations

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ============================================
// DATA STRUCTURES
// ============================================

// User represents a user in our API
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// APIResponse is a generic API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination information
type Meta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalPages int `json:"total_pages"`
	Total      int `json:"total"`
}

// ============================================
// 1. BASIC HTTP CLIENT - GET REQUESTS
// ============================================

func basicGETRequest() {
	fmt.Println("\n=== BASIC GET REQUEST ===")

	// Simple GET request
	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		log.Printf("Error making GET request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response: %v", err)
		return
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Content-Type: %s\n", resp.Header.Get("Content-Type"))
	fmt.Printf("Response Body:\n%s\n", string(body))
}

// ============================================
// 2. HTTP CLIENT WITH CUSTOM CONFIGURATION
// ============================================

func createCustomHTTPClient() *http.Client {
	// Create custom transport with timeout and connection pooling
	transport := &http.Transport{
		MaxIdleConns:        100,              // Maximum idle connections
		MaxIdleConnsPerHost: 10,               // Maximum idle connections per host
		IdleConnTimeout:     90 * time.Second, // How long idle connection stays open
	}

	// Create client with custom settings
	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second, // Overall request timeout
	}

	return client
}

func advancedGETRequest() {
	fmt.Println("\n=== ADVANCED GET REQUEST ===")

	client := createCustomHTTPClient()

	// Create request with context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://jsonplaceholder.typicode.com/users/1",
		nil,
	)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}

	// Add custom headers
	req.Header.Set("User-Agent", "Go-HTTP-Client/1.25")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer YOUR_TOKEN_HERE")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error executing request: %v", err)
		return
	}
	defer resp.Body.Close()

	// Parse JSON response
	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return
	}

	fmt.Printf("User: %+v\n", user)
}

// ============================================
// 3. GET REQUEST WITH QUERY PARAMETERS
// ============================================

func getRequestWithQueryParams() {
	fmt.Println("\n=== GET REQUEST WITH QUERY PARAMETERS ===")

	// Build URL with query parameters
	baseURL := "https://jsonplaceholder.typicode.com/posts"
	params := url.Values{}
	params.Add("userId", "1")
	params.Add("_limit", "3")

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())
	fmt.Printf("Request URL: %s\n", fullURL)

	resp, err := http.Get(fullURL)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Body.Close()

	// Decode array of posts
	var posts []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		log.Printf("Error decoding: %v", err)
		return
	}

	fmt.Printf("Retrieved %d posts:\n", len(posts))
	for i, post := range posts {
		fmt.Printf("%d. %s\n", i+1, post["title"])
	}
}

// ============================================
// 4. POST REQUEST WITH JSON BODY
// ============================================

func postJSONRequest() {
	fmt.Println("\n=== POST REQUEST WITH JSON ===")

	// Create data to send
	newUser := User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(newUser)
	if err != nil {
		log.Printf("Error marshaling JSON: %v", err)
		return
	}

	// Create POST request
	resp, err := http.Post(
		"https://jsonplaceholder.typicode.com/users",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Body.Close()

	// Read response
	var createdUser User
	if err := json.NewDecoder(resp.Body).Decode(&createdUser); err != nil {
		log.Printf("Error decoding response: %v", err)
		return
	}

	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Created User: %+v\n", createdUser)
}

// ============================================
// 5. POST REQUEST WITH FORM DATA
// ============================================

func postFormRequest() {
	fmt.Println("\n=== POST REQUEST WITH FORM DATA ===")

	// Create form data
	formData := url.Values{}
	formData.Set("name", "Jane Smith")
	formData.Set("email", "jane@example.com")
	formData.Set("message", "Hello from Go 1.25!")

	// Send form data
	resp, err := http.PostForm(
		"https://httpbin.org/post",
		formData,
	)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Body.Close()

	// Read response
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Response:\n%s\n", string(body))
}

// ============================================
// 6. PUT AND PATCH REQUESTS
// ============================================

func putAndPatchRequests() {
	fmt.Println("\n=== PUT AND PATCH REQUESTS ===")

	client := &http.Client{Timeout: 10 * time.Second}

	// PUT request (full update)
	putData := map[string]interface{}{
		"id":    1,
		"name":  "Updated Name",
		"email": "updated@example.com",
	}
	putJSON, _ := json.Marshal(putData)

	putReq, _ := http.NewRequest(
		http.MethodPut,
		"https://jsonplaceholder.typicode.com/users/1",
		bytes.NewBuffer(putJSON),
	)
	putReq.Header.Set("Content-Type", "application/json")

	putResp, err := client.Do(putReq)
	if err != nil {
		log.Printf("PUT error: %v", err)
		return
	}
	defer putResp.Body.Close()

	fmt.Printf("PUT Status: %d\n", putResp.StatusCode)

	// PATCH request (partial update)
	patchData := map[string]interface{}{
		"email": "patched@example.com",
	}
	patchJSON, _ := json.Marshal(patchData)

	patchReq, _ := http.NewRequest(
		http.MethodPatch,
		"https://jsonplaceholder.typicode.com/users/1",
		bytes.NewBuffer(patchJSON),
	)
	patchReq.Header.Set("Content-Type", "application/json")

	patchResp, err := client.Do(patchReq)
	if err != nil {
		log.Printf("PATCH error: %v", err)
		return
	}
	defer patchResp.Body.Close()

	fmt.Printf("PATCH Status: %d\n", patchResp.StatusCode)
}

// ============================================
// 7. DELETE REQUEST
// ============================================

func deleteRequest() {
	fmt.Println("\n=== DELETE REQUEST ===")

	client := &http.Client{Timeout: 10 * time.Second}

	req, err := http.NewRequest(
		http.MethodDelete,
		"https://jsonplaceholder.typicode.com/users/1",
		nil,
	)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("DELETE Status: %d\n", resp.StatusCode)
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNoContent {
		fmt.Println("Resource deleted successfully")
	}
}

// ============================================
// 8. HTTP SERVER - BASIC SETUP
// ============================================

// In-memory user storage
var users = []User{
	{ID: 1, Name: "Alice", Email: "alice@example.com", CreatedAt: time.Now()},
	{ID: 2, Name: "Bob", Email: "bob@example.com", CreatedAt: time.Now()},
}
var nextID = 3

// Middleware for logging
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s - Started", r.Method, r.URL.Path)

		next(w, r)

		duration := time.Since(start)
		log.Printf("%s %s - Completed in %v", r.Method, r.URL.Path, duration)
	}
}

// Middleware for CORS
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// Handler to get all users
func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := APIResponse{
		Success: true,
		Data:    users,
		Meta: &Meta{
			Page:    1,
			PerPage: len(users),
			Total:   len(users),
		},
	}

	json.NewEncoder(w).Encode(response)
}

// Handler to get single user
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	idStr := parts[len(parts)-1]
	var userID int
	fmt.Sscanf(idStr, "%d", &userID)

	// Find user
	for _, user := range users {
		if user.ID == userID {
			response := APIResponse{
				Success: true,
				Data:    user,
			}
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// User not found
	w.WriteHeader(http.StatusNotFound)
	response := APIResponse{
		Success: false,
		Error:   "User not found",
	}
	json.NewEncoder(w).Encode(response)
}

// Handler to create user
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var newUser User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		response := APIResponse{
			Success: false,
			Error:   "Invalid request body",
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// Set ID and timestamp
	newUser.ID = nextID
	nextID++
	newUser.CreatedAt = time.Now()

	// Add to storage
	users = append(users, newUser)

	// Return created user
	w.WriteHeader(http.StatusCreated)
	response := APIResponse{
		Success: true,
		Data:    newUser,
	}
	json.NewEncoder(w).Encode(response)
}

// Handler to update user
func updateUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID
	parts := strings.Split(r.URL.Path, "/")
	idStr := parts[len(parts)-1]
	var userID int
	fmt.Sscanf(idStr, "%d", &userID)

	// Parse request body
	var updatedUser User
	if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update user
	for i, user := range users {
		if user.ID == userID {
			users[i].Name = updatedUser.Name
			users[i].Email = updatedUser.Email

			response := APIResponse{
				Success: true,
				Data:    users[i],
			}
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// User not found
	http.Error(w, "User not found", http.StatusNotFound)
}

// Handler to delete user
func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID
	parts := strings.Split(r.URL.Path, "/")
	idStr := parts[len(parts)-1]
	var userID int
	fmt.Sscanf(idStr, "%d", &userID)

	// Delete user
	for i, user := range users {
		if user.ID == userID {
			users = append(users[:i], users[i+1:]...)

			response := APIResponse{
				Success: true,
				Data:    map[string]string{"message": "User deleted successfully"},
			}
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// User not found
	http.Error(w, "User not found", http.StatusNotFound)
}

// ============================================
// 9. STARTING THE HTTP SERVER
// ============================================

func startHTTPServer() {
	fmt.Println("\n=== STARTING HTTP SERVER ===")

	// Register routes with middleware
	http.HandleFunc("/users", corsMiddleware(loggingMiddleware(getUsersHandler)))
	http.HandleFunc("/users/create", corsMiddleware(loggingMiddleware(createUserHandler)))
	http.HandleFunc("/users/", corsMiddleware(loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getUserHandler(w, r)
		case http.MethodPut, http.MethodPatch:
			updateUserHandler(w, r)
		case http.MethodDelete:
			deleteUserHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Start server
	port := ":8080"
	fmt.Printf("Server starting on http://localhost%s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET    /health")
	fmt.Println("  GET    /users")
	fmt.Println("  GET    /users/{id}")
	fmt.Println("  POST   /users/create")
	fmt.Println("  PUT    /users/{id}")
	fmt.Println("  DELETE /users/{id}")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║      GO 1.25 - HTTP API EXAMPLES       ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Uncomment to run client examples
	/*
	basicGETRequest()
	advancedGETRequest()
	getRequestWithQueryParams()
	postJSONRequest()
	postFormRequest()
	putAndPatchRequests()
	deleteRequest()
	*/

	// Start server (comment this if running client examples)
	startHTTPServer()
}

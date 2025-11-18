// ============================================
// GO 1.25 HTTP STREAMING - ADVANCED EXAMPLES
// ============================================
// Complete guide to HTTP streaming, SSE, and chunked transfers

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// ============================================
// 1. SERVER-SENT EVENTS (SSE)
// ============================================

// Event represents a server-sent event
type Event struct {
	ID    string
	Event string
	Data  string
}

// SSEServer handles server-sent events
type SSEServer struct {
	clients map[chan Event]bool
	addCh   chan chan Event
	removeCh chan chan Event
	events  chan Event
}

// NewSSEServer creates a new SSE server
func NewSSEServer() *SSEServer {
	return &SSEServer{
		clients:  make(map[chan Event]bool),
		addCh:    make(chan chan Event),
		removeCh: make(chan chan Event),
		events:   make(chan Event, 10),
	}
}

// Run starts the SSE server event loop
func (s *SSEServer) Run() {
	go func() {
		for {
			select {
			case client := <-s.addCh:
				s.clients[client] = true
				log.Printf("Client connected. Total clients: %d", len(s.clients))

			case client := <-s.removeCh:
				delete(s.clients, client)
				close(client)
				log.Printf("Client disconnected. Total clients: %d", len(s.clients))

			case event := <-s.events:
				for client := range s.clients {
					select {
					case client <- event:
					case <-time.After(1 * time.Second):
						// Client is slow or disconnected
						delete(s.clients, client)
						close(client)
					}
				}
			}
		}
	}()
}

// Broadcast sends an event to all connected clients
func (s *SSEServer) Broadcast(event Event) {
	s.events <- event
}

// ServeHTTP handles SSE HTTP connections
func (s *SSEServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a channel for this client
	clientChan := make(chan Event)
	s.addCh <- clientChan

	// Remove client when connection closes
	defer func() {
		s.removeCh <- clientChan
	}()

	// Get flusher for immediate sending
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send initial connection event
	fmt.Fprintf(w, "data: Connected to SSE stream\n\n")
	flusher.Flush()

	// Stream events to client
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			// Client disconnected
			return

		case event := <-clientChan:
			// Send event to client
			if event.ID != "" {
				fmt.Fprintf(w, "id: %s\n", event.ID)
			}
			if event.Event != "" {
				fmt.Fprintf(w, "event: %s\n", event.Event)
			}
			fmt.Fprintf(w, "data: %s\n\n", event.Data)
			flusher.Flush()
		}
	}
}

// ============================================
// 2. SSE CLIENT
// ============================================

// SSEClient reads server-sent events
type SSEClient struct {
	url    string
	client *http.Client
}

// NewSSEClient creates a new SSE client
func NewSSEClient(url string) *SSEClient {
	return &SSEClient{
		url: url,
		client: &http.Client{
			Timeout: 0, // No timeout for streaming
		},
	}
}

// Subscribe connects to SSE endpoint and receives events
func (c *SSEClient) Subscribe(ctx context.Context) (<-chan Event, <-chan error) {
	eventChan := make(chan Event)
	errChan := make(chan error, 1)

	go func() {
		defer close(eventChan)
		defer close(errChan)

		req, err := http.NewRequestWithContext(ctx, "GET", c.url, nil)
		if err != nil {
			errChan <- err
			return
		}

		req.Header.Set("Accept", "text/event-stream")

		resp, err := c.client.Do(req)
		if err != nil {
			errChan <- err
			return
		}
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		var event Event

		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err != io.EOF {
					errChan <- err
				}
				return
			}

			line = line[:len(line)-1] // Remove newline

			if line == "" {
				// Empty line means event is complete
				if event.Data != "" {
					select {
					case eventChan <- event:
					case <-ctx.Done():
						return
					}
					event = Event{} // Reset
				}
				continue
			}

			// Parse event fields
			if len(line) > 6 && line[:6] == "data: " {
				event.Data = line[6:]
			} else if len(line) > 7 && line[:7] == "event: " {
				event.Event = line[7:]
			} else if len(line) > 4 && line[:4] == "id: " {
				event.ID = line[4:]
			}
		}
	}()

	return eventChan, errChan
}

// ============================================
// 3. CHUNKED TRANSFER ENCODING - SERVER
// ============================================

// StreamChunkedResponse sends data in chunks
func StreamChunkedResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Transfer-Encoding", "chunked")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Simulate processing and send chunks
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(w, "Chunk %d: Processing data...\n", i)
		flusher.Flush()
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Fprintf(w, "All chunks sent successfully!\n")
}

// ============================================
// 4. STREAMING JSON RESPONSES
// ============================================

// DataPoint represents a data point in our stream
type DataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Metric    string    `json:"metric"`
}

// StreamJSONArray streams JSON array elements
func StreamJSONArray(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Transfer-Encoding", "chunked")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Start JSON array
	fmt.Fprint(w, "[")
	flusher.Flush()

	// Stream data points
	for i := 0; i < 20; i++ {
		if i > 0 {
			fmt.Fprint(w, ",")
		}

		dataPoint := DataPoint{
			Timestamp: time.Now(),
			Value:     float64(i) * 1.5,
			Metric:    "cpu_usage",
		}

		jsonData, _ := json.Marshal(dataPoint)
		w.Write(jsonData)
		flusher.Flush()

		time.Sleep(200 * time.Millisecond)
	}

	// Close JSON array
	fmt.Fprint(w, "]")
	flusher.Flush()
}

// StreamJSONLines streams newline-delimited JSON
func StreamJSONLines(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Transfer-Encoding", "chunked")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	encoder := json.NewEncoder(w)

	// Stream data points as newline-delimited JSON
	for i := 0; i < 15; i++ {
		dataPoint := DataPoint{
			Timestamp: time.Now(),
			Value:     float64(i) * 2.0,
			Metric:    "memory_usage",
		}

		if err := encoder.Encode(dataPoint); err != nil {
			log.Printf("Error encoding JSON: %v", err)
			return
		}

		flusher.Flush()
		time.Sleep(300 * time.Millisecond)
	}
}

// ============================================
// 5. STREAMING FILE UPLOAD
// ============================================

// StreamFileUpload handles streaming file uploads
func StreamFileUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set a max upload size
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20) // 100 MB

	// Create a buffer to read chunks
	buf := make([]byte, 8192) // 8 KB chunks
	totalBytes := int64(0)

	log.Println("Starting file upload stream...")

	for {
		n, err := r.Body.Read(buf)
		if n > 0 {
			totalBytes += int64(n)
			// Process chunk here (e.g., write to file, upload to storage)
			log.Printf("Received chunk: %d bytes (total: %d)", n, totalBytes)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			http.Error(w, "Error reading upload", http.StatusInternalServerError)
			log.Printf("Error: %v", err)
			return
		}
	}

	response := map[string]interface{}{
		"success":     true,
		"totalBytes":  totalBytes,
		"message":     "File uploaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ============================================
// 6. STREAMING HTTP CLIENT - CHUNKED DOWNLOAD
// ============================================

// StreamDownload downloads and processes data in chunks
func StreamDownload(url string) error {
	fmt.Printf("\n=== STREAMING DOWNLOAD FROM %s ===\n", url)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Read in chunks
	buf := make([]byte, 4096) // 4 KB chunks
	totalBytes := 0

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			totalBytes += n
			// Process chunk (here we just count bytes)
			fmt.Printf("Downloaded: %d bytes (total: %d)\n", n, totalBytes)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("error reading response: %w", err)
		}
	}

	fmt.Printf("Download complete: %d total bytes\n", totalBytes)
	return nil
}

// ============================================
// 7. STREAMING JSON PARSING
// ============================================

// StreamParseJSON parses streaming JSON response
func StreamParseJSON(url string) error {
	fmt.Printf("\n=== STREAMING JSON PARSING FROM %s ===\n", url)

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Use decoder for streaming JSON parsing
	decoder := json.NewDecoder(resp.Body)

	// Read opening bracket of array
	_, err = decoder.Token()
	if err != nil {
		return err
	}

	count := 0
	// Decode array elements one by one
	for decoder.More() {
		var item map[string]interface{}
		if err := decoder.Decode(&item); err != nil {
			return err
		}

		count++
		fmt.Printf("Parsed item %d: %v\n", count, item["title"])

		// Process item in real-time without loading entire response
	}

	// Read closing bracket
	_, err = decoder.Token()
	if err != nil {
		return err
	}

	fmt.Printf("Parsed %d items total\n", count)
	return nil
}

// ============================================
// 8. LONG POLLING
// ============================================

// MessageQueue represents a simple message queue
type MessageQueue struct {
	messages chan string
}

var messageQueue = &MessageQueue{
	messages: make(chan string, 100),
}

// LongPollHandler implements long polling
func LongPollHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Wait for message or timeout
	select {
	case msg := <-messageQueue.messages:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":   msg,
			"timestamp": time.Now(),
		})

	case <-time.After(30 * time.Second):
		// Timeout - client should reconnect
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNoContent)

	case <-ctx.Done():
		// Client disconnected
		return
	}
}

// PublishMessageHandler publishes message to queue
func PublishMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var data struct {
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Try to send message (non-blocking)
	select {
	case messageQueue.messages <- data.Message:
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "Message queued",
		})
	default:
		http.Error(w, "Queue full", http.StatusServiceUnavailable)
	}
}

// ============================================
// 9. PROGRESSIVE RESPONSE STREAMING
// ============================================

// ProgressiveDataProcessor simulates data processing with progress updates
func ProgressiveDataProcessor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Transfer-Encoding", "chunked")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	tasks := []string{
		"Initializing system",
		"Loading data from database",
		"Processing records",
		"Applying transformations",
		"Validating results",
		"Generating report",
		"Finalizing output",
	}

	for i, task := range tasks {
		progress := float64(i+1) / float64(len(tasks)) * 100

		fmt.Fprintf(w, "[%3.0f%%] %s...\n", progress, task)
		flusher.Flush()

		// Simulate work
		time.Sleep(time.Duration(500+i*100) * time.Millisecond)
	}

	fmt.Fprintf(w, "\n✓ Processing complete!\n")
}

// ============================================
// 10. BIDIRECTIONAL STREAMING SIMULATION
// ============================================

// EchoStreamHandler echoes back data in real-time
func EchoStreamHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Transfer-Encoding", "chunked")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Read from request body and echo back in real-time
	reader := bufio.NewReader(r.Body)
	buf := make([]byte, 1024)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			// Echo back with timestamp
			timestamp := time.Now().Format("15:04:05.000")
			fmt.Fprintf(w, "[%s] Echo: %s", timestamp, string(buf[:n]))
			flusher.Flush()
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Printf("Error reading: %v", err)
			return
		}
	}
}

// ============================================
// HTTP SERVER SETUP
// ============================================

func startStreamingServer() {
	fmt.Println("\n=== STARTING HTTP STREAMING SERVER ===")

	// Create and start SSE server
	sseServer := NewSSEServer()
	sseServer.Run()

	// Goroutine to broadcast events periodically
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		counter := 0
		for range ticker.C {
			counter++
			sseServer.Broadcast(Event{
				ID:    fmt.Sprintf("%d", counter),
				Event: "update",
				Data:  fmt.Sprintf(`{"count": %d, "timestamp": "%s"}`, counter, time.Now().Format(time.RFC3339)),
			})
		}
	}()

	// Register handlers
	http.Handle("/sse", sseServer)
	http.HandleFunc("/chunked", StreamChunkedResponse)
	http.HandleFunc("/json-array", StreamJSONArray)
	http.HandleFunc("/json-lines", StreamJSONLines)
	http.HandleFunc("/upload", StreamFileUpload)
	http.HandleFunc("/poll", LongPollHandler)
	http.HandleFunc("/publish", PublishMessageHandler)
	http.HandleFunc("/progress", ProgressiveDataProcessor)
	http.HandleFunc("/echo", EchoStreamHandler)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	port := ":8081"
	fmt.Printf("Server started on http://localhost%s\n", port)
	fmt.Println("\nAvailable streaming endpoints:")
	fmt.Println("  GET  /sse          - Server-Sent Events stream")
	fmt.Println("  GET  /chunked      - Chunked transfer encoding")
	fmt.Println("  GET  /json-array   - Streaming JSON array")
	fmt.Println("  GET  /json-lines   - Newline-delimited JSON stream")
	fmt.Println("  POST /upload       - Streaming file upload")
	fmt.Println("  GET  /poll         - Long polling endpoint")
	fmt.Println("  POST /publish      - Publish message to poll queue")
	fmt.Println("  GET  /progress     - Progressive response streaming")
	fmt.Println("  POST /echo         - Echo stream (bidirectional)")
	fmt.Println("  GET  /health       - Health check")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

// ============================================
// CLIENT EXAMPLES
// ============================================

func runClientExamples() {
	fmt.Println("\n=== RUNNING CLIENT EXAMPLES ===")

	// Example 1: SSE Client
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sseClient := NewSSEClient("http://localhost:8081/sse")
	events, errs := sseClient.Subscribe(ctx)

	go func() {
		for {
			select {
			case event, ok := <-events:
				if !ok {
					return
				}
				fmt.Printf("Received SSE event: %+v\n", event)

			case err, ok := <-errs:
				if !ok {
					return
				}
				if err != nil {
					log.Printf("SSE error: %v", err)
				}
				return
			}
		}
	}()

	// Wait for events
	time.Sleep(6 * time.Second)

	// Example 2: Stream download
	// StreamDownload("https://jsonplaceholder.typicode.com/posts")

	// Example 3: Stream JSON parsing
	// StreamParseJSON("https://jsonplaceholder.typicode.com/posts")
}

// ============================================
// ADVANCED: MULTIPART STREAMING UPLOAD
// ============================================

// StreamMultipartUpload demonstrates streaming multipart upload
func StreamMultipartUpload(url string, data io.Reader) error {
	client := &http.Client{Timeout: 60 * time.Second}

	req, err := http.NewRequest("POST", url, data)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/octet-stream")

	// Use a custom transport with progress tracking
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Upload response: %s\n", string(body))

	return nil
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║   GO 1.25 - HTTP STREAMING EXAMPLES    ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Start server
	go startStreamingServer()

	// Wait for server to start
	time.Sleep(1 * time.Second)

	// Run client examples
	// Uncomment to run client examples
	// runClientExamples()

	// Keep main running
	select {}
}

# Go 1.25 - Complete Examples Guide

Comprehensive examples covering Go 1.25 from basics to advanced topics including HTTP APIs, streaming, sockets, and new Go 1.25 features.

## 📋 Table of Contents

- [Overview](#overview)
- [Go 1.25 What's New](#go-125-whats-new)
- [Examples Structure](#examples-structure)
- [Installation](#installation)
- [Running Examples](#running-examples)
- [Detailed Documentation](#detailed-documentation)

## 🌟 Overview

This repository contains comprehensive examples demonstrating:

1. **Basics** - Go fundamentals from variables to advanced patterns
2. **HTTP APIs** - Complete HTTP client/server implementation
3. **HTTP Streaming** - SSE, chunked transfers, streaming JSON
4. **Sockets** - TCP, UDP, Unix sockets, and WebSockets
5. **Go 1.25 Features** - Latest features including FlightRecorder, Green Tea GC, and more

## 🚀 Go 1.25 What's New

### Major Features

#### 1. **FlightRecorder API**
- Lightweight runtime execution tracing
- Continuous recording in ring buffer
- Capture last few seconds when errors occur
- Enables post-mortem debugging

```go
import "runtime/trace"

recorder := trace.NewFlightRecorder(10 * 1024 * 1024)
recorder.Start()

// On error, capture trace
if err := operation(); err != nil {
    f, _ := os.Create("trace.out")
    recorder.WriteTo(f)
    f.Close()
}
```

#### 2. **Green Tea GC (Experimental)**
- 10-40% reduction in GC overhead
- Improved small object scanning
- Better marking performance
- Enable with `GOEXPERIMENT=greenteagc`

```bash
GOEXPERIMENT=greenteagc go run main.go
```

#### 3. **Swiss Tables Map Implementation** (from Go 1.24)
- Faster map operations
- Better cache locality
- Reduced memory overhead
- Automatic in all Go 1.24+ code

#### 4. **Generic Type Aliases** (fully supported)
- Parameterized type aliases
- Better code reusability
- Simplified generic patterns

```go
type Pair[T any] struct {
    First, Second T
}

type IntPair = Pair[int]
```

#### 5. **JSON V2 (Experimental)**
- New `encoding/json/v2` package
- Improved streaming performance
- Better error messages
- Case-insensitive matching

#### 6. **TLS/Crypto Improvements**
- SHA-1 disabled in TLS 1.2
- FIPS 140-3 compliance
- Extended Master Secret required
- New crypto packages: `crypto/mlkem`, `crypto/hkdf`

## 📁 Examples Structure

```
go-examples/
├── basics/                  # Fundamental Go concepts
│   ├── main.go
│   └── go.mod
├── http-api/                # HTTP client and server
│   ├── main.go
│   └── go.mod
├── http-streaming/          # Streaming techniques
│   ├── main.go
│   └── go.mod
├── sockets/                 # Socket programming
│   ├── main.go
│   └── go.mod
├── go125-features/          # Go 1.25 specific features
│   ├── main.go
│   └── go.mod
└── README.md
```

## 💻 Installation

### Prerequisites

- Go 1.25 or later
- Terminal/Command line access

### Install Go 1.25

```bash
# Download from official site
# https://go.dev/dl/

# Verify installation
go version
# Should output: go version go1.25.x
```

### Clone/Download Examples

```bash
# Navigate to examples directory
cd go-examples
```

## 🏃 Running Examples

Each example is self-contained in its own directory.

### 1. Basics Examples

```bash
cd basics
go run main.go
```

**What you'll learn:**
- Variables and types
- Functions and methods
- Structs and interfaces
- Generics
- Concurrency (goroutines and channels)
- Error handling
- Slices and maps
- String manipulation

### 2. HTTP API Examples

```bash
cd http-api
go run main.go
```

**Server Mode** (default):
- Starts HTTP server on port 8080
- RESTful API with CRUD operations
- JSON request/response handling
- Middleware (logging, CORS)

**Available Endpoints:**
- `GET /health` - Health check
- `GET /users` - Get all users
- `GET /users/{id}` - Get user by ID
- `POST /users/create` - Create new user
- `PUT /users/{id}` - Update user
- `DELETE /users/{id}` - Delete user

**Client Examples:**
Edit `main.go` to uncomment client examples:
- Basic GET requests
- POST with JSON body
- Query parameters
- Custom headers
- PUT/PATCH/DELETE operations

### 3. HTTP Streaming Examples

```bash
cd http-streaming
go run main.go
```

**Server starts on port 8081:**

**Streaming Endpoints:**
- `GET /sse` - Server-Sent Events
- `GET /chunked` - Chunked transfer encoding
- `GET /json-array` - Streaming JSON array
- `GET /json-lines` - Newline-delimited JSON
- `POST /upload` - Streaming file upload
- `GET /poll` - Long polling
- `POST /publish` - Publish to poll queue
- `GET /progress` - Progressive response
- `POST /echo` - Echo stream

**Test SSE:**
```bash
# In another terminal
curl http://localhost:8081/sse
```

**Test Chunked Transfer:**
```bash
curl http://localhost:8081/chunked
```

**Test JSON Streaming:**
```bash
curl http://localhost:8081/json-array
curl http://localhost:8081/json-lines
```

### 4. Socket Programming Examples

```bash
cd sockets
go run main.go
```

**Servers started:**
- TCP Server (advanced protocol): port 9001
- UDP Server: port 9002
- WebSocket Server: http://localhost:8082/ws

**Test TCP Client:**
```bash
# In another terminal
telnet localhost 9001

# Send JSON message:
{"type":"echo","payload":{"message":"Hello"}}
```

**Test UDP Client:**
```bash
# Using nc (netcat)
echo "Hello UDP" | nc -u localhost 9002
```

**Test WebSocket:**
Open browser to: http://localhost:8082/

**Features Demonstrated:**
- Basic TCP server/client
- Advanced protocol-based TCP server
- UDP communication
- Unix domain sockets
- WebSocket implementation (from scratch)
- Connection pooling
- Timeouts and deadlines
- Context-based operations

### 5. Go 1.25 Features

```bash
cd go125-features
go run main.go
```

**Demonstrated Features:**
1. FlightRecorder API
2. Green Tea GC (experimental)
3. Generic type aliases
4. Swiss Tables map performance
5. Advanced worker pool pattern
6. Context patterns
7. Error handling
8. Performance profiling
9. JSON V2 (experimental)
10. Benchmarking

**Enable Experimental GC:**
```bash
GOEXPERIMENT=greenteagc go run main.go
```

**Run with Tracing:**
```bash
go run main.go
# Generates /tmp/trace_demo.out
go tool trace /tmp/trace_demo.out
```

## 📚 Detailed Documentation

### Basics (`basics/main.go`)

#### 1. Variables and Types
```go
// Type inference
name := "Go 1.25"

// Explicit types
var age int = 25

// Multiple declarations
var (
    x int = 10
    y int = 20
)
```

#### 2. Functions
```go
// Multiple return values
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Named returns
func calculate(x, y int) (sum, product int) {
    sum = x + y
    product = x * y
    return
}
```

#### 3. Structs and Methods
```go
type Person struct {
    Name string
    Age  int
}

// Value receiver
func (p Person) Greet() string {
    return "Hello, " + p.Name
}

// Pointer receiver (modifies original)
func (p *Person) HaveBirthday() {
    p.Age++
}
```

#### 4. Interfaces
```go
type Shape interface {
    Area() float64
}

type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}
```

#### 5. Generics
```go
func Max[T comparable](a, b T) T {
    if a > b {
        return a
    }
    return b
}
```

#### 6. Concurrency
```go
// Goroutines
go func() {
    // Runs concurrently
}()

// Channels
ch := make(chan int)
ch <- 42        // Send
value := <-ch   // Receive

// Buffered channels
ch := make(chan int, 10)

// Select
select {
case msg := <-ch1:
    fmt.Println(msg)
case msg := <-ch2:
    fmt.Println(msg)
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
}
```

### HTTP API (`http-api/main.go`)

#### Client Examples

**Basic GET:**
```go
resp, err := http.Get("https://api.example.com/users")
defer resp.Body.Close()

body, _ := io.ReadAll(resp.Body)
```

**POST JSON:**
```go
data := map[string]string{"name": "John"}
jsonData, _ := json.Marshal(data)

resp, err := http.Post(
    "https://api.example.com/users",
    "application/json",
    bytes.NewBuffer(jsonData),
)
```

**Custom Request:**
```go
req, _ := http.NewRequest("GET", url, nil)
req.Header.Set("Authorization", "Bearer token")

client := &http.Client{Timeout: 10 * time.Second}
resp, err := client.Do(req)
```

#### Server Examples

**Basic Handler:**
```go
http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
})

http.ListenAndServe(":8080", nil)
```

**Middleware:**
```go
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s", r.Method, r.URL.Path)
        next(w, r)
    }
}
```

### HTTP Streaming (`http-streaming/main.go`)

#### Server-Sent Events (SSE)

**Server:**
```go
func sseHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")

    flusher := w.(http.Flusher)

    for {
        fmt.Fprintf(w, "data: %s\n\n", message)
        flusher.Flush()
        time.Sleep(1 * time.Second)
    }
}
```

**Client:**
```javascript
const eventSource = new EventSource('/sse');
eventSource.onmessage = (event) => {
    console.log(event.data);
};
```

#### Chunked Transfer

```go
func chunkedHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Transfer-Encoding", "chunked")
    flusher := w.(http.Flusher)

    for i := 0; i < 10; i++ {
        fmt.Fprintf(w, "Chunk %d\n", i)
        flusher.Flush()
        time.Sleep(500 * time.Millisecond)
    }
}
```

#### Streaming JSON

```go
func streamJSON(w http.ResponseWriter, r *http.Request) {
    encoder := json.NewEncoder(w)

    for _, item := range items {
        encoder.Encode(item)
        w.(http.Flusher).Flush()
    }
}
```

### Socket Programming (`sockets/main.go`)

#### TCP Server

```go
listener, _ := net.Listen("tcp", ":9000")
defer listener.Close()

for {
    conn, _ := listener.Accept()
    go handleConnection(conn)
}

func handleConnection(conn net.Conn) {
    defer conn.Close()

    buffer := make([]byte, 1024)
    n, _ := conn.Read(buffer)

    conn.Write([]byte("Echo: " + string(buffer[:n])))
}
```

#### TCP Client

```go
conn, _ := net.Dial("tcp", "localhost:9000")
defer conn.Close()

conn.Write([]byte("Hello"))

buffer := make([]byte, 1024)
n, _ := conn.Read(buffer)
fmt.Println(string(buffer[:n]))
```

#### UDP Communication

```go
// Server
addr, _ := net.ResolveUDPAddr("udp", ":9000")
conn, _ := net.ListenUDP("udp", addr)

buffer := make([]byte, 1024)
n, clientAddr, _ := conn.ReadFromUDP(buffer)
conn.WriteToUDP([]byte("Echo"), clientAddr)

// Client
addr, _ := net.ResolveUDPAddr("udp", "localhost:9000")
conn, _ := net.DialUDP("udp", nil, addr)
conn.Write([]byte("Hello"))
```

#### WebSocket

```go
// Upgrade HTTP to WebSocket
func wsHandler(w http.ResponseWriter, r *http.Request) {
    // Perform handshake
    key := r.Header.Get("Sec-WebSocket-Key")
    acceptKey := computeAcceptKey(key)

    // Hijack connection
    conn, _, _ := w.(http.Hijacker).Hijack()

    // Send handshake response
    conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\n..."))

    // Read/write frames
}
```

### Go 1.25 Features (`go125-features/main.go`)

#### FlightRecorder

```go
import "runtime/trace"

// Create recorder
recorder := trace.NewFlightRecorder(10 * 1024 * 1024)
recorder.Start()

// Your application code

// On error, capture trace
if err != nil {
    f, _ := os.Create("trace.out")
    recorder.WriteTo(f)
    f.Close()
}

recorder.Stop()
```

**Analyze trace:**
```bash
go tool trace trace.out
```

#### Green Tea GC

```bash
# Enable experimental GC
GOEXPERIMENT=greenteagc go build
GOEXPERIMENT=greenteagc go run main.go
```

**Monitor GC:**
```go
var m runtime.MemStats
runtime.ReadMemStats(&m)

fmt.Printf("GC runs: %v\n", m.NumGC)
fmt.Printf("Pause time: %v ms\n", m.PauseTotalNs/1000000)
```

#### Worker Pool Pattern

```go
type WorkerPool struct {
    workers int
    tasks   chan Task
    results chan Result
}

func (wp *WorkerPool) Start(processor func(Task) Result) {
    for i := 0; i < wp.workers; i++ {
        go wp.worker(processor)
    }
}

func (wp *WorkerPool) worker(processor func(Task) Result) {
    for task := range wp.tasks {
        wp.results <- processor(task)
    }
}
```

#### Advanced Context Usage

```go
// Timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Cancellation
ctx, cancel := context.WithCancel(context.Background())
go func() {
    cancel() // Cancel from goroutine
}()

// Values
ctx := context.WithValue(context.Background(), "key", "value")
value := ctx.Value("key")

// Deadline
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
```

## 🎯 Best Practices

### 1. Error Handling

```go
// Always check errors
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}

// Custom error types
type MyError struct {
    Msg string
}

func (e *MyError) Error() string {
    return e.Msg
}
```

### 2. Concurrency

```go
// Use sync.WaitGroup for goroutines
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        // Work here
    }(i)
}

wg.Wait()
```

### 3. Resource Cleanup

```go
// Always use defer for cleanup
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()

// Multiple defers execute in LIFO order
defer fmt.Println("Last")
defer fmt.Println("First")
```

### 4. Context Propagation

```go
func processRequest(ctx context.Context, data string) error {
    // Pass context to sub-operations
    result, err := fetchData(ctx, data)
    if err != nil {
        return err
    }

    return saveData(ctx, result)
}
```

## 🔧 Troubleshooting

### Port Already in Use

```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Go Module Issues

```bash
# Initialize module
go mod init example

# Download dependencies
go mod download

# Tidy dependencies
go mod tidy
```

### Build Issues

```bash
# Clean build cache
go clean -cache

# Rebuild
go build -v
```

## 📖 Additional Resources

### Official Documentation
- [Go Documentation](https://go.dev/doc/)
- [Go 1.25 Release Notes](https://tip.golang.org/doc/go1.25)
- [Effective Go](https://go.dev/doc/effective_go)

### Learning Resources
- [Go by Example](https://gobyexample.com/)
- [Go Tour](https://go.dev/tour/)
- [Go Blog](https://go.dev/blog/)

### Tools
- [Go Playground](https://go.dev/play/)
- [Go Package Documentation](https://pkg.go.dev/)
- [Go Tool Trace](https://pkg.go.dev/cmd/trace)

## 🤝 Contributing

Feel free to:
- Report issues
- Suggest improvements
- Add more examples
- Fix bugs

## 📝 License

These examples are provided as-is for educational purposes.

## 🎓 Summary

This comprehensive guide covers:

✅ **Basics** - All fundamental Go concepts
✅ **HTTP APIs** - Complete client/server implementation
✅ **Streaming** - SSE, chunked transfers, real-time data
✅ **Sockets** - TCP, UDP, WebSockets from scratch
✅ **Go 1.25** - Latest features and improvements

Each example is:
- Fully commented
- Production-ready patterns
- Best practices included
- Real-world applicable

**Happy coding with Go 1.25! 🚀**

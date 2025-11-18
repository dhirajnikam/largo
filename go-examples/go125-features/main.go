// ============================================
// GO 1.25 NEW FEATURES - ADVANCED EXAMPLES
// ============================================
// Exploring the latest features introduced in Go 1.25

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/trace"
	"sync"
	"time"
)

// ============================================
// 1. FLIGHTRECORDER API (NEW IN GO 1.25)
// ============================================

// FlightRecorderExample demonstrates the new FlightRecorder API
// FlightRecorder provides lightweight runtime execution tracing
func FlightRecorderExample() {
	fmt.Println("\n=== FLIGHTRECORDER API ===")
	fmt.Println("The FlightRecorder API allows continuous recording of runtime")
	fmt.Println("execution traces in a ring buffer for debugging.")

	// Note: This is example code showing the API structure
	// Actual implementation requires Go 1.25+ runtime
	fmt.Println(`
Example usage:

import "runtime/trace"

// Create a flight recorder with 10MB buffer
recorder := trace.NewFlightRecorder(10 * 1024 * 1024)

// Start recording
recorder.Start()

// ... your application code runs ...

// When an error occurs, capture the trace
if err := criticalOperation(); err != nil {
    // Write last few seconds of trace to file
    f, _ := os.Create("trace.out")
    recorder.WriteTo(f)
    f.Close()

    // Analyze with: go tool trace trace.out
}

// Stop recording
recorder.Stop()
	`)

	// Simulated example
	demonstrateTracing()
}

// demonstrateTracing shows how to use basic tracing
func demonstrateTracing() {
	f, err := os.Create("/tmp/trace_demo.out")
	if err != nil {
		log.Printf("Could not create trace file: %v", err)
		return
	}
	defer f.Close()

	if err := trace.Start(f); err != nil {
		log.Printf("Could not start trace: %v", err)
		return
	}
	defer trace.Stop()

	// Create trace regions and tasks
	ctx := context.Background()

	// Task 1: Data processing
	ctx1, task1 := trace.NewTask(ctx, "DataProcessing")
	processData(ctx1)
	task1.End()

	// Task 2: Network operation
	ctx2, task2 := trace.NewTask(ctx, "NetworkOperation")
	simulateNetworkCall(ctx2)
	task2.End()

	fmt.Println("✓ Trace written to /tmp/trace_demo.out")
	fmt.Println("  Analyze with: go tool trace /tmp/trace_demo.out")
}

func processData(ctx context.Context) {
	defer trace.StartRegion(ctx, "DataProcessing").End()

	// Simulate data processing
	data := make([]int, 1000000)
	for i := range data {
		data[i] = i * 2
	}
}

func simulateNetworkCall(ctx context.Context) {
	defer trace.StartRegion(ctx, "NetworkCall").End()
	time.Sleep(50 * time.Millisecond)
}

// ============================================
// 2. EXPERIMENTAL GARBAGE COLLECTOR (GREEN TEA GC)
// ============================================

// GreenTeaGCExample demonstrates the new experimental GC
func GreenTeaGCExample() {
	fmt.Println("\n=== GREEN TEA GC (EXPERIMENTAL) ===")
	fmt.Println("Go 1.25 introduces an experimental GC with improved performance")
	fmt.Println("for small object marking and scanning.")
	fmt.Println()
	fmt.Println("To enable: set GOEXPERIMENT=greenteagc")
	fmt.Println("Expected: 10-40% reduction in GC overhead")
	fmt.Println()

	// Display current GC settings
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("Current GC Stats:\n")
	fmt.Printf("  Alloc: %v MB\n", m.Alloc/1024/1024)
	fmt.Printf("  TotalAlloc: %v MB\n", m.TotalAlloc/1024/1024)
	fmt.Printf("  Sys: %v MB\n", m.Sys/1024/1024)
	fmt.Printf("  NumGC: %v\n", m.NumGC)
	fmt.Printf("  PauseTotalNs: %v ms\n", m.PauseTotalNs/1000000)

	// Demonstrate GC pressure with small objects
	fmt.Println("\nCreating GC pressure with small objects...")

	start := time.Now()
	allocateSmallObjects()
	elapsed := time.Since(start)

	runtime.ReadMemStats(&m)
	fmt.Printf("\nAfter allocation:\n")
	fmt.Printf("  Time elapsed: %v\n", elapsed)
	fmt.Printf("  NumGC: %v\n", m.NumGC)
	fmt.Printf("  PauseTotalNs: %v ms\n", m.PauseTotalNs/1000000)

	fmt.Println("\nNote: With Green Tea GC enabled, you would see:")
	fmt.Println("  - Faster small object scanning")
	fmt.Println("  - Reduced GC pause times")
	fmt.Println("  - Better overall throughput")
}

func allocateSmallObjects() {
	// Allocate many small objects to stress test GC
	const iterations = 1000000

	for i := 0; i < iterations; i++ {
		// Create small structs
		_ = struct {
			a, b, c int
		}{i, i + 1, i + 2}

		// Periodically force GC to see the effect
		if i%100000 == 0 {
			runtime.GC()
		}
	}
}

// ============================================
// 3. GENERIC TYPE ALIASES (GO 1.24+, IMPROVED IN 1.25)
// ============================================

// Define generic type aliases
type Pair[T any] struct {
	First, Second T
}

// Generic type alias
type IntPair = Pair[int]
type StringPair = Pair[string]

// Generic function with type alias
type Mapper[T, U any] func(T) U

// Chaining type aliases
type IntToStringMapper = Mapper[int, string]
type StringToIntMapper = Mapper[string, int]

func GenericTypeAliasExample() {
	fmt.Println("\n=== GENERIC TYPE ALIASES ===")

	// Use type aliases
	p1 := IntPair{First: 10, Second: 20}
	p2 := StringPair{First: "hello", Second: "world"}

	fmt.Printf("IntPair: %+v\n", p1)
	fmt.Printf("StringPair: %+v\n", p2)

	// Use function type aliases
	var intToStr IntToStringMapper = func(i int) string {
		return fmt.Sprintf("Number: %d", i)
	}

	var strToInt StringToIntMapper = func(s string) int {
		return len(s)
	}

	fmt.Printf("IntToString: %s\n", intToStr(42))
	fmt.Printf("StringToInt: %d\n", strToInt("hello"))

	// Generic map operations
	numbers := []int{1, 2, 3, 4, 5}
	mapped := MapSlice(numbers, intToStr)
	fmt.Printf("Mapped: %v\n", mapped)
}

func MapSlice[T, U any](slice []T, mapper Mapper[T, U]) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = mapper(v)
	}
	return result
}

// ============================================
// 4. IMPROVED MAP IMPLEMENTATION (SWISS TABLES)
// ============================================

// SwissTablesExample demonstrates the new map implementation
func SwissTablesExample() {
	fmt.Println("\n=== SWISS TABLES MAP IMPLEMENTATION ===")
	fmt.Println("Go 1.24+ uses Swiss Tables for better map performance")
	fmt.Println()

	// Benchmark map operations
	sizes := []int{100, 1000, 10000, 100000}

	for _, size := range sizes {
		m := make(map[int]int, size)

		// Insert
		start := time.Now()
		for i := 0; i < size; i++ {
			m[i] = i * 2
		}
		insertTime := time.Since(start)

		// Lookup
		start = time.Now()
		for i := 0; i < size; i++ {
			_ = m[i]
		}
		lookupTime := time.Since(start)

		// Delete
		start = time.Now()
		for i := 0; i < size/2; i++ {
			delete(m, i)
		}
		deleteTime := time.Since(start)

		fmt.Printf("Size: %6d | Insert: %8v | Lookup: %8v | Delete: %8v\n",
			size, insertTime, lookupTime, deleteTime)
	}

	fmt.Println("\nSwiss Tables improvements:")
	fmt.Println("  - Better cache locality")
	fmt.Println("  - Reduced memory overhead")
	fmt.Println("  - Faster lookups and insertions")
}

// ============================================
// 5. IMPROVED CONCURRENCY PATTERNS
// ============================================

// WorkerPool demonstrates efficient worker pool pattern
type WorkerPool struct {
	workers   int
	tasks     chan Task
	results   chan Result
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
}

type Task struct {
	ID   int
	Data interface{}
}

type Result struct {
	TaskID int
	Output interface{}
	Error  error
}

func NewWorkerPool(workers int) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		workers: workers,
		tasks:   make(chan Task, workers*2),
		results: make(chan Result, workers*2),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (wp *WorkerPool) Start(processor func(Task) (interface{}, error)) {
	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(i, processor)
	}
}

func (wp *WorkerPool) worker(id int, processor func(Task) (interface{}, error)) {
	defer wp.wg.Done()

	for {
		select {
		case <-wp.ctx.Done():
			return

		case task, ok := <-wp.tasks:
			if !ok {
				return
			}

			output, err := processor(task)
			wp.results <- Result{
				TaskID: task.ID,
				Output: output,
				Error:  err,
			}
		}
	}
}

func (wp *WorkerPool) Submit(task Task) {
	wp.tasks <- task
}

func (wp *WorkerPool) Close() {
	close(wp.tasks)
	wp.wg.Wait()
	close(wp.results)
}

func (wp *WorkerPool) Shutdown() {
	wp.cancel()
	wp.wg.Wait()
	close(wp.results)
}

func WorkerPoolExample() {
	fmt.Println("\n=== ADVANCED WORKER POOL ===")

	pool := NewWorkerPool(4)

	// Start workers
	pool.Start(func(task Task) (interface{}, error) {
		// Simulate processing
		time.Sleep(100 * time.Millisecond)
		return fmt.Sprintf("Processed: %v", task.Data), nil
	})

	// Submit tasks
	go func() {
		for i := 0; i < 10; i++ {
			pool.Submit(Task{
				ID:   i,
				Data: fmt.Sprintf("Task-%d", i),
			})
		}
		pool.Close()
	}()

	// Collect results
	for result := range pool.results {
		if result.Error != nil {
			fmt.Printf("Task %d failed: %v\n", result.TaskID, result.Error)
		} else {
			fmt.Printf("Task %d: %v\n", result.TaskID, result.Output)
		}
	}

	fmt.Println("✓ All tasks completed")
}

// ============================================
// 6. CONTEXT PATTERNS
// ============================================

// ContextPatternsExample demonstrates advanced context usage
func ContextPatternsExample() {
	fmt.Println("\n=== ADVANCED CONTEXT PATTERNS ===")

	// Pattern 1: Timeout context
	ctxTimeout, cancel1 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel1()

	if err := operationWithTimeout(ctxTimeout); err != nil {
		fmt.Printf("Timeout operation: %v\n", err)
	}

	// Pattern 2: Cancellation context
	ctxCancel, cancel2 := context.WithCancel(context.Background())

	go func() {
		time.Sleep(1 * time.Second)
		cancel2()
	}()

	if err := operationWithCancellation(ctxCancel); err != nil {
		fmt.Printf("Cancelled operation: %v\n", err)
	}

	// Pattern 3: Context with values
	type contextKey string
	const userIDKey contextKey = "userID"

	ctxValue := context.WithValue(context.Background(), userIDKey, "user123")
	operationWithContext(ctxValue, userIDKey)

	// Pattern 4: Deadline context
	deadline := time.Now().Add(3 * time.Second)
	ctxDeadline, cancel3 := context.WithDeadline(context.Background(), deadline)
	defer cancel3()

	operationWithDeadline(ctxDeadline)
}

func operationWithTimeout(ctx context.Context) error {
	select {
	case <-time.After(1 * time.Second):
		fmt.Println("✓ Operation completed within timeout")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func operationWithCancellation(ctx context.Context) error {
	select {
	case <-time.After(5 * time.Second):
		return fmt.Errorf("should have been cancelled")
	case <-ctx.Done():
		fmt.Println("✓ Operation cancelled as expected")
		return ctx.Err()
	}
}

func operationWithContext(ctx context.Context, key interface{}) {
	if userID, ok := ctx.Value(key).(string); ok {
		fmt.Printf("✓ Operating with user ID: %s\n", userID)
	}
}

func operationWithDeadline(ctx context.Context) {
	deadline, ok := ctx.Deadline()
	if ok {
		remaining := time.Until(deadline)
		fmt.Printf("✓ Deadline set: %v remaining\n", remaining)
	}
}

// ============================================
// 7. ADVANCED ERROR HANDLING PATTERNS
// ============================================

// Custom error types
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %s (value: %v): %s",
		e.Field, e.Value, e.Message)
}

type DatabaseError struct {
	Operation string
	Err       error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("database error during %s: %v", e.Operation, e.Err)
}

func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// Error handling example
func ErrorHandlingExample() {
	fmt.Println("\n=== ADVANCED ERROR HANDLING ===")

	// Error wrapping
	err := processUser("john@example.com")
	if err != nil {
		fmt.Printf("Error: %v\n", err)

		// Error unwrapping
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			fmt.Printf("Validation error on field: %s\n", valErr.Field)
		}

		var dbErr *DatabaseError
		if errors.As(err, &dbErr) {
			fmt.Printf("Database operation failed: %s\n", dbErr.Operation)
		}
	}
}

// Import errors package for proper error handling
import "errors"

func processUser(email string) error {
	if err := validateEmail(email); err != nil {
		return fmt.Errorf("failed to process user: %w", err)
	}

	if err := saveToDatabase(email); err != nil {
		return &DatabaseError{
			Operation: "insert user",
			Err:       err,
		}
	}

	return nil
}

func validateEmail(email string) error {
	if len(email) < 5 {
		return &ValidationError{
			Field:   "email",
			Value:   email,
			Message: "email too short",
		}
	}
	return nil
}

func saveToDatabase(email string) error {
	// Simulate database operation
	return nil
}

// ============================================
// 8. PERFORMANCE PROFILING
// ============================================

func PerformanceProfilingExample() {
	fmt.Println("\n=== PERFORMANCE PROFILING ===")

	// CPU profiling
	fmt.Println("CPU Profiling:")
	fmt.Println(`
import "runtime/pprof"

f, _ := os.Create("cpu.prof")
pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()

// Your code here

// Analyze with: go tool pprof cpu.prof
	`)

	// Memory profiling
	fmt.Println("\nMemory Profiling:")
	fmt.Println(`
import "runtime/pprof"

f, _ := os.Create("mem.prof")
pprof.WriteHeapProfile(f)
f.Close()

// Analyze with: go tool pprof mem.prof
	`)

	// Current memory stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	stats := map[string]interface{}{
		"Alloc":      fmt.Sprintf("%v MB", m.Alloc/1024/1024),
		"TotalAlloc": fmt.Sprintf("%v MB", m.TotalAlloc/1024/1024),
		"Sys":        fmt.Sprintf("%v MB", m.Sys/1024/1024),
		"NumGC":      m.NumGC,
		"Goroutines": runtime.NumGoroutine(),
	}

	fmt.Println("\nCurrent Runtime Stats:")
	for key, value := range stats {
		fmt.Printf("  %-12s: %v\n", key, value)
	}
}

// ============================================
// 9. JSON V2 (EXPERIMENTAL)
// ============================================

func JSONV2Example() {
	fmt.Println("\n=== JSON V2 (EXPERIMENTAL) ===")
	fmt.Println("Go 1.25 introduces experimental encoding/json/v2 package")
	fmt.Println("with improved performance and features.")
	fmt.Println()

	// Standard JSON encoding
	type User struct {
		ID        int       `json:"id"`
		Name      string    `json:"name"`
		Email     string    `json:"email"`
		CreatedAt time.Time `json:"created_at"`
	}

	user := User{
		ID:        1,
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
	}

	// Encode
	jsonData, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Println("Standard JSON encoding:")
	fmt.Println(string(jsonData))

	// Decode
	var decoded User
	if err := json.Unmarshal(jsonData, &decoded); err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("\nDecoded: %+v\n", decoded)

	fmt.Println("\nJSON V2 improvements:")
	fmt.Println("  - Better streaming performance")
	fmt.Println("  - Improved error messages")
	fmt.Println("  - More control over encoding/decoding")
	fmt.Println("  - Case-insensitive matching")
}

// ============================================
// 10. BENCHMARK EXAMPLE
// ============================================

func BenchmarkExample() {
	fmt.Println("\n=== BENCHMARKING ===")

	// Demonstrate different approaches
	iterations := 1000000

	// Approach 1: Using strings.Builder
	start := time.Now()
	var builder strings.Builder
	for i := 0; i < iterations; i++ {
		builder.WriteString("x")
	}
	_ = builder.String()
	builderTime := time.Since(start)

	// Approach 2: Using string concatenation
	start = time.Now()
	s := ""
	for i := 0; i < 1000; i++ { // Much fewer iterations
		s += "x"
	}
	concatTime := time.Since(start)

	// Approach 3: Using bytes.Buffer
	start = time.Now()
	var buffer bytes.Buffer
	for i := 0; i < iterations; i++ {
		buffer.WriteString("x")
	}
	_ = buffer.String()
	bufferTime := time.Since(start)

	fmt.Printf("String concatenation methods (%d iterations):\n", iterations)
	fmt.Printf("  strings.Builder: %v\n", builderTime)
	fmt.Printf("  Concatenation:   %v (1000 iterations)\n", concatTime)
	fmt.Printf("  bytes.Buffer:    %v\n", bufferTime)
}

// Import bytes for buffer usage
import "bytes"
import "strings"

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║    GO 1.25 - NEW FEATURES SHOWCASE     ║")
	fmt.Println("╚════════════════════════════════════════╝")

	fmt.Printf("\nGo Version: %s\n", runtime.Version())
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("CPUs: %d\n", runtime.NumCPU())

	// Run all examples
	FlightRecorderExample()
	GreenTeaGCExample()
	GenericTypeAliasExample()
	SwissTablesExample()
	WorkerPoolExample()
	ContextPatternsExample()
	ErrorHandlingExample()
	PerformanceProfilingExample()
	JSONV2Example()
	BenchmarkExample()

	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║         ALL EXAMPLES COMPLETE!         ║")
	fmt.Println("╚════════════════════════════════════════╝")
}

// ============================================
// GO 1.25 SOCKET PROGRAMMING - ADVANCED
// ============================================
// Complete guide to TCP, UDP, Unix sockets, and WebSockets

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ============================================
// 1. TCP SERVER - BASIC
// ============================================

// SimpleTCPServer demonstrates basic TCP server
func SimpleTCPServer(port string) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Error starting TCP server: %v", err)
	}
	defer listener.Close()

	fmt.Printf("TCP Server listening on port %s\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		// Handle connection in goroutine
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	fmt.Printf("Client connected: %s\n", clientAddr)

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	// Read data from client
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		if err != io.EOF {
			log.Printf("Error reading from client %s: %v", clientAddr, err)
		}
		return
	}

	message := string(buffer[:n])
	fmt.Printf("Received from %s: %s", clientAddr, message)

	// Echo back to client
	response := fmt.Sprintf("Echo: %s", message)
	conn.Write([]byte(response))

	fmt.Printf("Client disconnected: %s\n", clientAddr)
}

// ============================================
// 2. TCP CLIENT - BASIC
// ============================================

// SimpleTCPClient demonstrates basic TCP client
func SimpleTCPClient(host, port, message string) error {
	fmt.Println("\n=== TCP CLIENT ===")

	// Connect to server
	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		return fmt.Errorf("error connecting: %w", err)
	}
	defer conn.Close()

	fmt.Printf("Connected to %s:%s\n", host, port)

	// Send message
	_, err = conn.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("error sending data: %w", err)
	}
	fmt.Printf("Sent: %s", message)

	// Read response
	buffer := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	n, err := conn.Read(buffer)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	fmt.Printf("Received: %s", string(buffer[:n]))
	return nil
}

// ============================================
// 3. ADVANCED TCP SERVER - PROTOCOL BASED
// ============================================

// Message represents a protocol message
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// TCPServer is an advanced TCP server with protocol handling
type TCPServer struct {
	listener  net.Listener
	clients   map[string]net.Conn
	clientsMu sync.RWMutex
	handlers  map[string]MessageHandler
}

// MessageHandler handles specific message types
type MessageHandler func(conn net.Conn, payload json.RawMessage) error

// NewTCPServer creates a new TCP server
func NewTCPServer(port string) (*TCPServer, error) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, err
	}

	return &TCPServer{
		listener: listener,
		clients:  make(map[string]net.Conn),
		handlers: make(map[string]MessageHandler),
	}, nil
}

// RegisterHandler registers a message type handler
func (s *TCPServer) RegisterHandler(msgType string, handler MessageHandler) {
	s.handlers[msgType] = handler
}

// Start starts the TCP server
func (s *TCPServer) Start() {
	fmt.Printf("Advanced TCP Server listening on %s\n", s.listener.Addr())

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

func (s *TCPServer) handleConnection(conn net.Conn) {
	clientID := conn.RemoteAddr().String()
	fmt.Printf("Client connected: %s\n", clientID)

	// Register client
	s.clientsMu.Lock()
	s.clients[clientID] = conn
	s.clientsMu.Unlock()

	// Cleanup on disconnect
	defer func() {
		conn.Close()
		s.clientsMu.Lock()
		delete(s.clients, clientID)
		s.clientsMu.Unlock()
		fmt.Printf("Client disconnected: %s\n", clientID)
	}()

	// Read messages
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()

		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			log.Printf("Error parsing message from %s: %v", clientID, err)
			continue
		}

		// Find and execute handler
		if handler, ok := s.handlers[msg.Type]; ok {
			if err := handler(conn, msg.Payload); err != nil {
				log.Printf("Error handling message type %s: %v", msg.Type, err)
			}
		} else {
			log.Printf("Unknown message type: %s", msg.Type)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from %s: %v", clientID, err)
	}
}

// Broadcast sends a message to all connected clients
func (s *TCPServer) Broadcast(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}

	data = append(data, '\n')

	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()

	for clientID, conn := range s.clients {
		if _, err := conn.Write(data); err != nil {
			log.Printf("Error broadcasting to %s: %v", clientID, err)
		}
	}
}

// ============================================
// 4. UDP SERVER AND CLIENT
// ============================================

// UDPServer demonstrates UDP server
func UDPServer(port string) {
	addr, err := net.ResolveUDPAddr("udp", ":"+port)
	if err != nil {
		log.Fatalf("Error resolving UDP address: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("Error starting UDP server: %v", err)
	}
	defer conn.Close()

	fmt.Printf("UDP Server listening on port %s\n", port)

	buffer := make([]byte, 1024)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Error reading UDP: %v", err)
			continue
		}

		message := string(buffer[:n])
		fmt.Printf("UDP received from %s: %s", clientAddr, message)

		// Echo back
		response := fmt.Sprintf("UDP Echo: %s", message)
		_, err = conn.WriteToUDP([]byte(response), clientAddr)
		if err != nil {
			log.Printf("Error writing UDP response: %v", err)
		}
	}
}

// UDPClient demonstrates UDP client
func UDPClient(host, port, message string) error {
	fmt.Println("\n=== UDP CLIENT ===")

	addr, err := net.ResolveUDPAddr("udp", host+":"+port)
	if err != nil {
		return fmt.Errorf("error resolving address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("error connecting: %w", err)
	}
	defer conn.Close()

	// Send message
	_, err = conn.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("error sending: %w", err)
	}
	fmt.Printf("Sent UDP: %s", message)

	// Read response
	buffer := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	n, err := conn.Read(buffer)
	if err != nil {
		return fmt.Errorf("error reading: %w", err)
	}

	fmt.Printf("Received UDP: %s", string(buffer[:n]))
	return nil
}

// ============================================
// 5. UNIX DOMAIN SOCKETS
// ============================================

// UnixSocketServer demonstrates Unix domain socket server
func UnixSocketServer(socketPath string) {
	// Remove existing socket file
	if err := syscallRemoveSocket(socketPath); err != nil {
		log.Printf("Warning: %v", err)
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		log.Fatalf("Error creating Unix socket: %v", err)
	}
	defer listener.Close()
	defer syscallRemoveSocket(socketPath)

	fmt.Printf("Unix socket server listening on %s\n", socketPath)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting: %v", err)
			continue
		}

		go func(c net.Conn) {
			defer c.Close()

			buffer := make([]byte, 1024)
			n, err := c.Read(buffer)
			if err != nil {
				log.Printf("Error reading: %v", err)
				return
			}

			fmt.Printf("Unix socket received: %s", string(buffer[:n]))

			// Echo back
			c.Write([]byte(fmt.Sprintf("Unix Echo: %s", buffer[:n])))
		}(conn)
	}
}

// Helper function for socket cleanup (platform-independent)
func syscallRemoveSocket(path string) error {
	return nil // Simplified for cross-platform compatibility
}

// ============================================
// 6. WEBSOCKET SERVER (Manual Implementation)
// ============================================

// WebSocketFrame represents a WebSocket frame
type WebSocketFrame struct {
	Fin     bool
	Opcode  byte
	Masked  bool
	Payload []byte
}

const (
	OpcodeContinuation = 0x0
	OpcodeText         = 0x1
	OpcodeBinary       = 0x2
	OpcodeClose        = 0x8
	OpcodePing         = 0x9
	OpcodePong         = 0xA
)

// WebSocketServer handles WebSocket connections
type WebSocketServer struct {
	clients   map[*WebSocketConn]bool
	clientsMu sync.RWMutex
	broadcast chan []byte
}

// WebSocketConn represents a WebSocket connection
type WebSocketConn struct {
	conn net.Conn
	mu   sync.Mutex
}

// NewWebSocketServer creates a new WebSocket server
func NewWebSocketServer() *WebSocketServer {
	return &WebSocketServer{
		clients:   make(map[*WebSocketConn]bool),
		broadcast: make(chan []byte, 256),
	}
}

// Run starts the broadcast loop
func (ws *WebSocketServer) Run() {
	go func() {
		for {
			message := <-ws.broadcast

			ws.clientsMu.RLock()
			for client := range ws.clients {
				go client.WriteText(string(message))
			}
			ws.clientsMu.RUnlock()
		}
	}()
}

// ServeHTTP handles WebSocket upgrade
func (ws *WebSocketServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Check if WebSocket upgrade is requested
	if r.Header.Get("Upgrade") != "websocket" {
		http.Error(w, "Expected WebSocket", http.StatusBadRequest)
		return
	}

	// Perform WebSocket handshake
	key := r.Header.Get("Sec-WebSocket-Key")
	acceptKey := computeAcceptKey(key)

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	conn, bufrw, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Send handshake response
	response := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n\r\n",
		acceptKey,
	)

	bufrw.WriteString(response)
	bufrw.Flush()

	// Create WebSocket connection
	wsConn := &WebSocketConn{conn: conn}

	// Register client
	ws.clientsMu.Lock()
	ws.clients[wsConn] = true
	ws.clientsMu.Unlock()

	fmt.Printf("WebSocket client connected from %s\n", conn.RemoteAddr())

	// Handle messages
	go wsConn.ReadLoop(ws)

	// Cleanup on disconnect
	defer func() {
		ws.clientsMu.Lock()
		delete(ws.clients, wsConn)
		ws.clientsMu.Unlock()
		conn.Close()
		fmt.Printf("WebSocket client disconnected: %s\n", conn.RemoteAddr())
	}()
}

// ReadLoop reads WebSocket frames
func (wc *WebSocketConn) ReadLoop(server *WebSocketServer) {
	for {
		frame, err := wc.ReadFrame()
		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading frame: %v", err)
			}
			return
		}

		switch frame.Opcode {
		case OpcodeText:
			fmt.Printf("WebSocket received: %s\n", string(frame.Payload))
			// Broadcast to all clients
			server.broadcast <- frame.Payload

		case OpcodeBinary:
			fmt.Printf("WebSocket received binary: %d bytes\n", len(frame.Payload))

		case OpcodeClose:
			return

		case OpcodePing:
			wc.WritePong(frame.Payload)
		}
	}
}

// ReadFrame reads a single WebSocket frame
func (wc *WebSocketConn) ReadFrame() (*WebSocketFrame, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(wc.conn, header); err != nil {
		return nil, err
	}

	frame := &WebSocketFrame{
		Fin:    header[0]&0x80 != 0,
		Opcode: header[0] & 0x0F,
		Masked: header[1]&0x80 != 0,
	}

	// Read payload length
	payloadLen := uint64(header[1] & 0x7F)

	if payloadLen == 126 {
		lenBytes := make([]byte, 2)
		if _, err := io.ReadFull(wc.conn, lenBytes); err != nil {
			return nil, err
		}
		payloadLen = uint64(binary.BigEndian.Uint16(lenBytes))
	} else if payloadLen == 127 {
		lenBytes := make([]byte, 8)
		if _, err := io.ReadFull(wc.conn, lenBytes); err != nil {
			return nil, err
		}
		payloadLen = binary.BigEndian.Uint64(lenBytes)
	}

	// Read masking key if masked
	var maskKey []byte
	if frame.Masked {
		maskKey = make([]byte, 4)
		if _, err := io.ReadFull(wc.conn, maskKey); err != nil {
			return nil, err
		}
	}

	// Read payload
	frame.Payload = make([]byte, payloadLen)
	if _, err := io.ReadFull(wc.conn, frame.Payload); err != nil {
		return nil, err
	}

	// Unmask payload if needed
	if frame.Masked {
		for i := range frame.Payload {
			frame.Payload[i] ^= maskKey[i%4]
		}
	}

	return frame, nil
}

// WriteText writes a text message
func (wc *WebSocketConn) WriteText(message string) error {
	return wc.WriteFrame(OpcodeText, []byte(message))
}

// WritePong writes a pong frame
func (wc *WebSocketConn) WritePong(payload []byte) error {
	return wc.WriteFrame(OpcodePong, payload)
}

// WriteFrame writes a WebSocket frame
func (wc *WebSocketConn) WriteFrame(opcode byte, payload []byte) error {
	wc.mu.Lock()
	defer wc.mu.Unlock()

	var frame bytes.Buffer

	// First byte: FIN + opcode
	frame.WriteByte(0x80 | opcode)

	// Payload length
	length := len(payload)
	if length < 126 {
		frame.WriteByte(byte(length))
	} else if length < 65536 {
		frame.WriteByte(126)
		binary.Write(&frame, binary.BigEndian, uint16(length))
	} else {
		frame.WriteByte(127)
		binary.Write(&frame, binary.BigEndian, uint64(length))
	}

	// Payload
	frame.Write(payload)

	_, err := wc.conn.Write(frame.Bytes())
	return err
}

// computeAcceptKey computes WebSocket accept key
func computeAcceptKey(key string) string {
	const magic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	h := sha256.New()
	h.Write([]byte(key + magic))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// ============================================
// 7. CONNECTION POOLING
// ============================================

// ConnectionPool manages a pool of connections
type ConnectionPool struct {
	connections chan net.Conn
	factory     func() (net.Conn, error)
	mu          sync.Mutex
	maxSize     int
}

// NewConnectionPool creates a new connection pool
func NewConnectionPool(maxSize int, factory func() (net.Conn, error)) *ConnectionPool {
	return &ConnectionPool{
		connections: make(chan net.Conn, maxSize),
		factory:     factory,
		maxSize:     maxSize,
	}
}

// Get retrieves a connection from the pool
func (p *ConnectionPool) Get() (net.Conn, error) {
	select {
	case conn := <-p.connections:
		return conn, nil
	default:
		return p.factory()
	}
}

// Put returns a connection to the pool
func (p *ConnectionPool) Put(conn net.Conn) {
	select {
	case p.connections <- conn:
	default:
		conn.Close()
	}
}

// Close closes all pooled connections
func (p *ConnectionPool) Close() {
	close(p.connections)
	for conn := range p.connections {
		conn.Close()
	}
}

// ============================================
// 8. TIMEOUT AND DEADLINE EXAMPLES
// ============================================

// TCPClientWithTimeout demonstrates connection with timeout
func TCPClientWithTimeout(host, port string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", host+":"+port, timeout)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Set read/write deadlines
	deadline := time.Now().Add(5 * time.Second)
	conn.SetDeadline(deadline)

	// Send data
	_, err = conn.Write([]byte("Hello with timeout\n"))
	if err != nil {
		return err
	}

	// Read response
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		return err
	}

	fmt.Printf("Response: %s", string(buffer[:n]))
	return nil
}

// ============================================
// 9. CONTEXT-BASED DIALING
// ============================================

// DialWithContext dials with context support
func DialWithContext(ctx context.Context, network, address string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, network, address)
}

// TCPClientWithContext demonstrates context-based connection
func TCPClientWithContext() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := DialWithContext(ctx, "tcp", "localhost:9000")
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Println("Connected with context")
	return nil
}

// ============================================
// MAIN FUNCTION
// ============================================

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║   GO 1.25 - SOCKET PROGRAMMING        ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Choose which server to run:

	// 1. Simple TCP Server
	// go SimpleTCPServer("9000")

	// 2. Advanced TCP Server with protocol
	tcpServer, err := NewTCPServer("9001")
	if err != nil {
		log.Fatal(err)
	}

	// Register message handlers
	tcpServer.RegisterHandler("echo", func(conn net.Conn, payload json.RawMessage) error {
		var data map[string]string
		json.Unmarshal(payload, &data)

		response := Message{
			Type:    "echo_response",
			Payload: payload,
		}
		responseData, _ := json.Marshal(response)
		responseData = append(responseData, '\n')

		conn.Write(responseData)
		return nil
	})

	tcpServer.RegisterHandler("broadcast", func(conn net.Conn, payload json.RawMessage) error {
		tcpServer.Broadcast(Message{
			Type:    "broadcast_message",
			Payload: payload,
		})
		return nil
	})

	go tcpServer.Start()

	// 3. UDP Server
	go UDPServer("9002")

	// 4. WebSocket Server
	wsServer := NewWebSocketServer()
	wsServer.Run()

	http.Handle("/ws", wsServer)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `
			<html>
			<body>
				<h1>WebSocket Test</h1>
				<div id="messages"></div>
				<input type="text" id="input" />
				<button onclick="send()">Send</button>
				<script>
					const ws = new WebSocket('ws://localhost:8082/ws');
					ws.onmessage = (e) => {
						document.getElementById('messages').innerHTML += '<p>' + e.data + '</p>';
					};
					function send() {
						ws.send(document.getElementById('input').value);
						document.getElementById('input').value = '';
					}
				</script>
			</body>
			</html>
		`)
	})

	fmt.Println("\nServers started:")
	fmt.Println("  TCP (advanced): localhost:9001")
	fmt.Println("  UDP:            localhost:9002")
	fmt.Println("  WebSocket:      http://localhost:8082/ws")

	go http.ListenAndServe(":8082", nil)

	// Keep running
	select {}
}

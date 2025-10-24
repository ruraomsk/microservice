// cmd/bus_server/main.go
package main

import (
    "fmt"
    "net"
    "os"
    "os/signal"
    "sync"
    "syscall"
)

type BusServer struct {
    clients map[net.Conn]string
    mu      sync.Mutex
    port    string
}

func NewBusServer(port string) *BusServer {
    return &BusServer{
        clients: make(map[net.Conn]string),
        port:    port,
    }
}

func (bs *BusServer) Start() error {
    listener, err := net.Listen("tcp", ":"+bs.port)
    if err != nil {
        return err
    }
    defer listener.Close()
    
    fmt.Printf("🚀 Bus Server started on port %s\n", bs.port)
    fmt.Printf("📡 Waiting for services to connect...\n")
    
    go bs.handleSignals()
    
    for {
        conn, err := listener.Accept()
        if err != nil {
            fmt.Printf("❌ Error accepting connection: %v\n", err)
            continue
        }
        
        clientAddr := conn.RemoteAddr().String()
        bs.mu.Lock()
        bs.clients[conn] = clientAddr
        bs.mu.Unlock()
        
        fmt.Printf("✅ New client connected: %s\n", clientAddr)
        fmt.Printf("📊 Active connections: %d\n", len(bs.clients))
        
        go bs.handleClient(conn)
    }
}

func (bs *BusServer) handleClient(conn net.Conn) {
    defer func() {
        conn.Close()
        bs.mu.Lock()
        clientAddr := bs.clients[conn]
        delete(bs.clients, conn)
        bs.mu.Unlock()
        fmt.Printf("🔌 Client disconnected: %s\n", clientAddr)
        fmt.Printf("📊 Active connections: %d\n", len(bs.clients))
    }()
    
    buffer := make([]byte, 4096)
    
    for {
        n, err := conn.Read(buffer)
        if err != nil {
            return
        }
        
        bs.broadcast(buffer[:n], conn)
    }
}

func (bs *BusServer) broadcast(data []byte, sender net.Conn) {
    bs.mu.Lock()
    defer bs.mu.Unlock()
    
    for client := range bs.clients {
        if client != sender {
            _, err := client.Write(data)
            if err != nil {
                delete(bs.clients, client)
                client.Close()
            }
        }
    }
}

func (bs *BusServer) handleSignals() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Bus Server...")
    bs.mu.Lock()
    for client := range bs.clients {
        client.Close()
    }
    bs.mu.Unlock()
    os.Exit(0)
}

func main() {
    port := "8080"
    if len(os.Args) > 1 {
        port = os.Args[1]
    }
    
    server := NewBusServer(port)
    if err := server.Start(); err != nil {
        fmt.Printf("❌ Failed to start bus server: %v\n", err)
        os.Exit(1)
    }
}
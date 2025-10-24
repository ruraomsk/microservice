// bus/bus.go
package bus

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/ruraomsk/microservice/common"
)

type Bus struct {
	address     string
	serviceName string
	listeners   map[string][]common.MessageHandler
	mu          sync.RWMutex
	conn        net.Conn
	connected   bool
}

func NewBus(address, serviceName string) *Bus {
	return &Bus{
		address:     address,
		serviceName: serviceName,
		listeners:   make(map[string][]common.MessageHandler),
		connected:   false,
	}
}

func (b *Bus) Connect() error {
	// var err error
	maxRetries := 5

	for i := 0; i < maxRetries; i++ {
		conn, err := net.Dial("tcp", b.address)
		if err == nil {
			b.conn = conn
			b.connected = true

			// Запускаем обработку входящих сообщений
			go b.handleIncoming()

			fmt.Printf("✅ %s connected to bus at %s\n", b.serviceName, b.address)
			return nil
		}

		fmt.Printf("⚠️  %s cannot connect to bus (attempt %d/%d): %v\n",
			b.serviceName, i+1, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("failed to connect to bus after %d attempts", maxRetries)
}

func (b *Bus) IsConnected() bool {
	return b.connected
}

func (b *Bus) Subscribe(messageType string, handler common.MessageHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.listeners[messageType] = append(b.listeners[messageType], handler)
	fmt.Printf("📨 %s subscribed to: %s\n", b.serviceName, messageType)
}

func (b *Bus) Publish(msg common.Message) error {
	if !b.connected {
		return fmt.Errorf("bus not connected")
	}

	msg.From = b.serviceName
	msg.Timestamp = time.Now().Unix()

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	data = append(data, '\n')

	b.mu.Lock()
	defer b.mu.Unlock()

	_, err = b.conn.Write(data)
	if err != nil {
		b.connected = false
		return err
	}

	fmt.Printf("📤 %s → %s [%s]\n", b.serviceName, msg.To, msg.Type)
	return nil
}

func (b *Bus) handleIncoming() {
	buffer := make([]byte, 4096)
	temp := make([]byte, 0)

	for b.connected {
		n, err := b.conn.Read(buffer)
		if err != nil {
			fmt.Printf("❌ %s error reading from bus: %v\n", b.serviceName, err)
			b.connected = false
			return
		}

		temp = append(temp, buffer[:n]...)

		for {
			idx := -1
			for i, v := range temp {
				if v == '\n' {
					idx = i
					break
				}
			}

			if idx == -1 {
				break
			}

			messageData := temp[:idx]
			temp = temp[idx+1:]

			var msg common.Message
			if err := json.Unmarshal(messageData, &msg); err == nil {
				fmt.Printf("📥 %s ← %s [%s]\n", b.serviceName, msg.From, msg.Type)
				b.dispatchMessage(msg)
			}
		}
	}
}

func (b *Bus) dispatchMessage(msg common.Message) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if handlers, exists := b.listeners[msg.Type]; exists {
		for _, handler := range handlers {
			go func(h common.MessageHandler) {
				if err := h(msg); err != nil {
					fmt.Printf("❌ %s handler error: %v\n", b.serviceName, err)
				}
			}(handler)
		}
	}
}

func (b *Bus) Close() {
	if b.conn != nil {
		b.conn.Close()
	}
	b.connected = false
}

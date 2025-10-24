// cmd/power_service/main.go
package main

import (
    "fmt"
    "microservice/bus"
    "microservice/common"
    "os"
    "os/signal"
    "syscall"
    "time"
)

type PowerService struct {
    bus     *bus.Bus
    status  bool
    voltage float64
    current float64
}

func NewPowerService(bus *bus.Bus) *PowerService {
    return &PowerService{
        bus:     bus,
        status:  false,
        voltage: 0.0,
        current: 0.0,
    }
}

func (ps *PowerService) Start() error {
    // Подписываемся на сообщения
    ps.bus.Subscribe("power_control", ps.handlePowerControl)
    ps.bus.Subscribe("status_request", ps.handleStatusRequest)
    ps.bus.Subscribe("system_shutdown", ps.handleSystemShutdown)
    
    // Запускаем мониторинг
    go ps.monitoring()
    
    fmt.Println("🔋 Power Service started")
    
    // Ожидаем сигналов завершения
    ps.waitForShutdown()
    return nil
}

func (ps *PowerService) handlePowerControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        if command, exists := data["command"]; exists {
            switch command {
            case "on":
                ps.status = true
                ps.voltage = 12.0
                ps.current = 1.5
                fmt.Println("🔌 Power turned ON")
            case "off":
                ps.status = false
                ps.voltage = 0.0
                ps.current = 0.0
                fmt.Println("🔌 Power turned OFF")
            }
            
            // Отправляем подтверждение
            ps.bus.Publish(common.Message{
                To:   msg.From,
                Type: "power_status",
                Data: common.PowerStatus{
                    Status:  ps.status,
                    Voltage: ps.voltage,
                    Current: ps.current,
                },
            })
        }
    }
    return nil
}

func (ps *PowerService) handleStatusRequest(msg common.Message) error {
    ps.bus.Publish(common.Message{
        To:   msg.From,
        Type: "power_status",
        Data: common.PowerStatus{
            Status:  ps.status,
            Voltage: ps.voltage,
            Current: ps.current,
        },
    })
    return nil
}

func (ps *PowerService) handleSystemShutdown(msg common.Message) error {
    fmt.Println("🛑 System shutdown requested")
    ps.status = false
    ps.voltage = 0.0
    ps.current = 0.0
    return nil
}

func (ps *PowerService) monitoring() {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        if ps.status {
            // Имитация изменения параметров питания
            ps.voltage = 11.8 + (0.4 * (time.Now().Unix() % 10) / 10.0)
            ps.current = 1.3 + (0.4 * (time.Now().Unix() % 5) / 10.0)
            
            ps.bus.Publish(common.Message{
                To:   "monitoring",
                Type: "power_metrics",
                Data: common.PowerStatus{
                    Status:  ps.status,
                    Voltage: ps.voltage,
                    Current: ps.current,
                },
            })
        }
    }
}

func (ps *PowerService) waitForShutdown() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Power Service...")
    ps.bus.Close()
    os.Exit(0)
}

func main() {
    busAddress := "localhost:8080"
    if len(os.Args) > 1 {
        busAddress = os.Args[1]
    }
    
    messageBus := bus.NewBus(busAddress, "power_service")
    
    if err := messageBus.Connect(); err != nil {
        fmt.Printf("❌ Failed to connect to bus: %v\n", err)
        os.Exit(1)
    }
    
    service := NewPowerService(messageBus)
    if err := service.Start(); err != nil {
        fmt.Printf("❌ Service error: %v\n", err)
        os.Exit(1)
    }
}
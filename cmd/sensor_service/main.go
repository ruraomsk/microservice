// cmd/sensor_service/main.go
package main

import (
    "fmt"
    "math/rand"
    "microservice/bus"
    "microservice/common"
    "os"
    "os/signal"
    "syscall"
    "time"
)

type SensorService struct {
    bus        *bus.Bus
    sensors    common.SensorData
    isSampling bool
}

func NewSensorService(bus *bus.Bus) *SensorService {
    return &SensorService{
        bus: bus,
        sensors: common.SensorData{
            Temperature: 25.0,
            Humidity:    45.0,
            Pressure:    1013.25,
        },
        isSampling: false,
    }
}

func (ss *SensorService) Start() error {
    ss.bus.Subscribe("sensor_control", ss.handleSensorControl)
    ss.bus.Subscribe("sensor_read", ss.handleSensorRead)
    ss.bus.Subscribe("system_shutdown", ss.handleSystemShutdown)
    
    go ss.sensorSampling()
    
    fmt.Println("🌡️  Sensor Service started")
    
    ss.waitForShutdown()
    return nil
}

func (ss *SensorService) handleSensorControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        if command, exists := data["command"]; exists {
            switch command {
            case "start_sampling":
                ss.isSampling = true
                fmt.Println("📊 Sensor sampling started")
            case "stop_sampling":
                ss.isSampling = false
                fmt.Println("📊 Sensor sampling stopped")
            }
        }
    }
    return nil
}

func (ss *SensorService) handleSensorRead(msg common.Message) error {
    ss.bus.Publish(common.Message{
        To:   msg.From,
        Type: "sensor_data",
        Data: ss.sensors,
    })
    return nil
}

func (ss *SensorService) handleSystemShutdown(msg common.Message) error {
    fmt.Println("🛑 System shutdown requested")
    ss.isSampling = false
    return nil
}

func (ss *SensorService) sensorSampling() {
    ticker := time.NewTicker(2 * time.Second)
    defer ticker.Stop()
    
    rand.Seed(time.Now().UnixNano())
    
    for range ticker.C {
        if ss.isSampling {
            // Имитация данных сенсоров
            ss.sensors.Temperature = 20 + rand.Float64()*15
            ss.sensors.Humidity = 30 + rand.Float64()*40
            ss.sensors.Pressure = 1000 + rand.Float64()*30
            
            ss.bus.Publish(common.Message{
                To:   "monitoring",
                Type: "sensor_update",
                Data: ss.sensors,
            })
        }
    }
}

func (ss *SensorService) waitForShutdown() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Sensor Service...")
    ss.bus.Close()
    os.Exit(0)
}

func main() {
    busAddress := "localhost:8080"
    if len(os.Args) > 1 {
        busAddress = os.Args[1]
    }
    
    messageBus := bus.NewBus(busAddress, "sensor_service")
    
    if err := messageBus.Connect(); err != nil {
        fmt.Printf("❌ Failed to connect to bus: %v\n", err)
        os.Exit(1)
    }
    
    service := NewSensorService(messageBus)
    if err := service.Start(); err != nil {
        fmt.Printf("❌ Service error: %v\n", err)
        os.Exit(1)
    }
}
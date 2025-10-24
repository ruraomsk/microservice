// cmd/device_service/main.go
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

type DeviceService struct {
    bus           *bus.Bus
    deviceID      string
    isRunning     bool
    mode          string
    startTime     time.Time
    errorCount    int
    firmwareVersion string
}

func NewDeviceService(bus *bus.Bus, deviceID string) *DeviceService {
    return &DeviceService{
        bus:            bus,
        deviceID:       deviceID,
        isRunning:      false,
        mode:          "idle",
        startTime:      time.Now(),
        errorCount:     0,
        firmwareVersion: "1.0.0",
    }
}

func (ds *DeviceService) Start() error {
    // Подписываемся на сообщения
    ds.bus.Subscribe("device_control", ds.handleDeviceControl)
    ds.bus.Subscribe("device_status", ds.handleStatusRequest)
    ds.bus.Subscribe("firmware_update", ds.handleFirmwareUpdate)
    ds.bus.Subscribe("system_shutdown", ds.handleSystemShutdown)
    ds.bus.Subscribe("emergency_stop", ds.handleEmergencyStop)
    
    // Запускаем основной цикл устройства
    go ds.deviceLoop()
    
    // Запускаем мониторинг здоровья
    go ds.healthMonitoring()
    
    fmt.Printf("🔧 Device Service started (ID: %s)\n", ds.deviceID)
    
    // Отправляем начальный статус
    ds.publishStatus()
    
    ds.waitForShutdown()
    return nil
}

func (ds *DeviceService) handleDeviceControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        if command, exists := data["command"]; exists {
            switch command {
            case "start":
                if !ds.isRunning {
                    ds.isRunning = true
                    ds.mode = "running"
                    ds.startTime = time.Now()
                    fmt.Println("🚀 Device started")
                    
                    // Отправляем подтверждение
                    ds.bus.Publish(common.Message{
                        To:   msg.From,
                        Type: "device_started",
                        Data: map[string]interface{}{
                            "device_id": ds.deviceID,
                            "mode":      ds.mode,
                        },
                    })
                }
                
            case "stop":
                if ds.isRunning {
                    ds.isRunning = false
                    ds.mode = "idle"
                    fmt.Println("🛑 Device stopped")
                    
                    ds.bus.Publish(common.Message{
                        To:   msg.From,
                        Type: "device_stopped",
                        Data: map[string]interface{}{
                            "device_id": ds.deviceID,
                        },
                    })
                }
                
            case "reset":
                ds.isRunning = false
                ds.mode = "reset"
                ds.errorCount = 0
                fmt.Println("🔄 Device reset")
                
                // Имитация процесса сброса
                time.AfterFunc(2*time.Second, func() {
                    ds.mode = "idle"
                    ds.publishStatus()
                })
                
            case "calibrate":
                if !ds.isRunning {
                    ds.mode = "calibration"
                    fmt.Println("📐 Starting calibration...")
                    
                    // Имитация калибровки
                    go func() {
                        time.Sleep(3 * time.Second)
                        if ds.mode == "calibration" {
                            ds.mode = "idle"
                            fmt.Println("✅ Calibration completed")
                            ds.publishStatus()
                            
                            ds.bus.Publish(common.Message{
                                To:   msg.From,
                                Type: "calibration_complete",
                                Data: map[string]interface{}{
                                    "device_id": ds.deviceID,
                                },
                            })
                        }
                    }()
                }
            }
            
            // Обновляем режим если указан
            if mode, exists := data["mode"]; exists {
                ds.mode = mode.(string)
            }
            
            // Публикуем обновленный статус
            ds.publishStatus()
        }
    }
    return nil
}

func (ds *DeviceService) handleStatusRequest(msg common.Message) error {
    ds.publishStatusTo(msg.From)
    return nil
}

func (ds *DeviceService) handleFirmwareUpdate(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        if version, exists := data["version"]; exists {
            fmt.Printf("📦 Firmware update requested: %s\n", version)
            
            ds.mode = "updating"
            ds.publishStatus()
            
            // Имитация процесса обновления прошивки
            go func() {
                time.Sleep(5 * time.Second)
                
                ds.firmwareVersion = version.(string)
                ds.mode = "idle"
                ds.errorCount = 0
                
                fmt.Printf("✅ Firmware updated to version: %s\n", ds.firmwareVersion)
                ds.publishStatus()
                
                ds.bus.Publish(common.Message{
                    To:   "all",
                    Type: "firmware_update_complete",
                    Data: map[string]interface{}{
                        "device_id": ds.deviceID,
                        "version":   ds.firmwareVersion,
                    },
                })
            }()
        }
    }
    return nil
}

func (ds *DeviceService) handleSystemShutdown(msg common.Message) error {
    fmt.Println("🛑 System shutdown requested")
    ds.isRunning = false
    ds.mode = "shutdown"
    ds.publishStatus()
    return nil
}

func (ds *DeviceService) handleEmergencyStop(msg common.Message) error {
    fmt.Println("🚨 EMERGENCY STOP triggered")
    ds.isRunning = false
    ds.mode = "emergency_stop"
    ds.errorCount++
    
    ds.publishStatus()
    
    // Автоматический сброс через 10 секунд
    time.AfterFunc(10*time.Second, func() {
        if ds.mode == "emergency_stop" {
            ds.mode = "idle"
            fmt.Println("🔄 Emergency stop auto-reset")
            ds.publishStatus()
        }
    })
    
    return nil
}

func (ds *DeviceService) deviceLoop() {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    operationCounter := 0
    
    for range ticker.C {
        if ds.isRunning && ds.mode == "running" {
            operationCounter++
            
            // Имитация работы устройства
            ds.bus.Publish(common.Message{
                To:   "monitoring",
                Type: "device_heartbeat",
                Data: map[string]interface{}{
                    "device_id":        ds.deviceID,
                    "timestamp":        time.Now().Unix(),
                    "mode":            ds.mode,
                    "operation_count": operationCounter,
                    "uptime":          int(time.Since(ds.startTime).Seconds()),
                },
            })
            
            // Имитация случайных ошибок (1% вероятность)
            if time.Now().UnixNano()%100 == 0 {
                ds.errorCount++
                fmt.Printf("⚠️  Device error detected (count: %d)\n", ds.errorCount)
                
                ds.bus.Publish(common.Message{
                    To:   "error_handler",
                    Type: "device_error",
                    Data: map[string]interface{}{
                        "device_id":   ds.deviceID,
                        "error_count": ds.errorCount,
                        "severity":   "warning",
                        "message":    "Random operational error",
                    },
                })
            }
        }
    }
}

func (ds *DeviceService) healthMonitoring() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        ds.bus.Publish(common.Message{
            To:   "health_monitor",
            Type: "device_health",
            Data: map[string]interface{}{
                "device_id":        ds.deviceID,
                "is_running":       ds.isRunning,
                "mode":            ds.mode,
                "error_count":      ds.errorCount,
                "firmware_version": ds.firmwareVersion,
                "uptime":          int(time.Since(ds.startTime).Seconds()),
                "timestamp":        time.Now().Unix(),
            },
        })
    }
}

func (ds *DeviceService) publishStatus() {
    ds.bus.Publish(common.Message{
        To:   "all",
        Type: "device_status",
        Data: common.DeviceStatus{
            DeviceID:  ds.deviceID,
            IsRunning: ds.isRunning,
            Mode:      ds.mode,
            Uptime:    time.Now().Unix(),
        },
    })
}

func (ds *DeviceService) publishStatusTo(recipient string) {
    ds.bus.Publish(common.Message{
        To:   recipient,
        Type: "device_status",
        Data: map[string]interface{}{
            "device_id":        ds.deviceID,
            "is_running":       ds.isRunning,
            "mode":            ds.mode,
            "firmware_version": ds.firmwareVersion,
            "error_count":      ds.errorCount,
            "uptime":          int(time.Since(ds.startTime).Seconds()),
            "start_time":       ds.startTime.Format(time.RFC3339),
        },
    })
}

func (ds *DeviceService) waitForShutdown() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Device Service...")
    
    // Останавливаем устройство перед выходом
    ds.isRunning = false
    ds.mode = "shutdown"
    
    // Отправляем финальный статус
    ds.publishStatus()
    
    ds.bus.Close()
    os.Exit(0)
}

func main() {
    busAddress := "localhost:8080"
    deviceID := "MCU-001"
    
    // Парсинг аргументов командной строки
    if len(os.Args) > 1 {
        busAddress = os.Args[1]
    }
    if len(os.Args) > 2 {
        deviceID = os.Args[2]
    }
    
    fmt.Printf("🔧 Starting Device Service (ID: %s)\n", deviceID)
    fmt.Printf("📡 Connecting to bus: %s\n", busAddress)
    
    messageBus := bus.NewBus(busAddress, "device_service")
    
    if err := messageBus.Connect(); err != nil {
        fmt.Printf("❌ Failed to connect to bus: %v\n", err)
        os.Exit(1)
    }
    
    service := NewDeviceService(messageBus, deviceID)
    if err := service.Start(); err != nil {
        fmt.Printf("❌ Service error: %v\n", err)
        os.Exit(1)
    }
}
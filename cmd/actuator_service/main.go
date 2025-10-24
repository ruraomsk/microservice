// cmd/actuator_service/main.go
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

type ActuatorService struct {
    bus     *bus.Bus
    relays  map[int]bool
    pwm     map[int]float64
    motors  map[int]int
}

func NewActuatorService(bus *bus.Bus) *ActuatorService {
    return &ActuatorService{
        bus: bus,
        relays: map[int]bool{
            1: false,
            2: false,
            3: false,
            4: false,
        },
        pwm: map[int]float64{
            1: 0.0,
            2: 0.0,
            3: 0.0,
        },
        motors: map[int]int{
            1: 0, // скорость от -100 до 100
            2: 0,
        },
    }
}

func (as *ActuatorService) Start() error {
    as.bus.Subscribe("relay_control", as.handleRelayControl)
    as.bus.Subscribe("pwm_control", as.handlePWMControl)
    as.bus.Subscribe("motor_control", as.handleMotorControl)
    as.bus.Subscribe("actuator_status", as.handleStatusRequest)
    as.bus.Subscribe("system_shutdown", as.handleSystemShutdown)
    as.bus.Subscribe("emergency_stop", as.handleEmergencyStop)
    
    // Запускаем мониторинг состояния актуаторов
    go as.actuatorMonitoring()
    
    fmt.Println("⚙️  Actuator Service started")
    
    // Публикуем начальный статус
    as.publishStatus()
    
    as.waitForShutdown()
    return nil
}

func (as *ActuatorService) handleRelayControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        relayID, rok := data["relay_id"].(float64)
        state, sok := data["state"].(bool)
        
        if rok && sok {
            relayIDInt := int(relayID)
            if _, exists := as.relays[relayIDInt]; exists {
                as.relays[relayIDInt] = state
                fmt.Printf("🔌 Relay %d set to %v\n", relayIDInt, state)
                
                // Подтверждение
                as.bus.Publish(common.Message{
                    To:   msg.From,
                    Type: "relay_status",
                    Data: map[string]interface{}{
                        "relay_id": relayIDInt,
                        "state":    state,
                    },
                })
                
                // Публикуем обновленный статус
                as.publishStatus()
            }
        }
    }
    return nil
}

func (as *ActuatorService) handlePWMControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        pwmID, pok := data["pwm_id"].(float64)
        duty, dok := data["duty"].(float64)
        
        if pok && dok {
            pwmIDInt := int(pwmID)
            if duty >= 0 && duty <= 100 {
                as.pwm[pwmIDInt] = duty
                fmt.Printf("📊 PWM %d set to %.1f%%\n", pwmIDInt, duty)
                
                as.bus.Publish(common.Message{
                    To:   msg.From,
                    Type: "pwm_status",
                    Data: map[string]interface{}{
                        "pwm_id": pwmIDInt,
                        "duty":   duty,
                    },
                })
                
                as.publishStatus()
            }
        }
    }
    return nil
}

func (as *ActuatorService) handleMotorControl(msg common.Message) error {
    if data, ok := msg.Data.(map[string]interface{}); ok {
        motorID, mok := data["motor_id"].(float64)
        speed, sok := data["speed"].(float64)
        
        if mok && sok {
            motorIDInt := int(motorID)
            speedInt := int(speed)
            
            if speedInt >= -100 && speedInt <= 100 {
                as.motors[motorIDInt] = speedInt
                fmt.Printf("🏁 Motor %d set to %d%%\n", motorIDInt, speedInt)
                
                as.bus.Publish(common.Message{
                    To:   msg.From,
                    Type: "motor_status",
                    Data: map[string]interface{}{
                        "motor_id": motorIDInt,
                        "speed":   speedInt,
                    },
                })
                
                as.publishStatus()
            }
        }
    }
    return nil
}

func (as *ActuatorService) handleStatusRequest(msg common.Message) error {
    as.publishStatusTo(msg.From)
    return nil
}

func (as *ActuatorService) handleSystemShutdown(msg common.Message) error {
    fmt.Println("🛑 System shutdown requested - turning off all actuators")
    
    // Выключаем все реле при shutdown
    for id := range as.relays {
        as.relays[id] = false
    }
    
    // Сбрасываем PWM и моторы
    for id := range as.pwm {
        as.pwm[id] = 0.0
    }
    
    for id := range as.motors {
        as.motors[id] = 0
    }
    
    as.publishStatus()
    return nil
}

func (as *ActuatorService) handleEmergencyStop(msg common.Message) error {
    fmt.Println("🚨 EMERGENCY STOP - disabling all actuators")
    
    // Немедленно выключаем все
    for id := range as.relays {
        as.relays[id] = false
    }
    
    for id := range as.pwm {
        as.pwm[id] = 0.0
    }
    
    for id := range as.motors {
        as.motors[id] = 0
    }
    
    as.publishStatus()
    return nil
}

func (as *ActuatorService) actuatorMonitoring() {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        as.bus.Publish(common.Message{
            To:   "monitoring",
            Type: "actuator_metrics",
            Data: map[string]interface{}{
                "relays": as.relays,
                "pwm":    as.pwm,
                "motors": as.motors,
                "timestamp": time.Now().Unix(),
            },
        })
    }
}

func (as *ActuatorService) publishStatus() {
    as.bus.Publish(common.Message{
        To:   "all",
        Type: "actuator_status",
        Data: map[string]interface{}{
            "relays": as.relays,
            "pwm":    as.pwm,
            "motors": as.motors,
        },
    })
}

func (as *ActuatorService) publishStatusTo(recipient string) {
    as.bus.Publish(common.Message{
        To:   recipient,
        Type: "actuator_status",
        Data: map[string]interface{}{
            "relays": as.relays,
            "pwm":    as.pwm,
            "motors": as.motors,
        },
    })
}

func (as *ActuatorService) waitForShutdown() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Actuator Service...")
    
    // Безопасное отключение
    as.handleSystemShutdown(common.Message{})
    
    as.bus.Close()
    os.Exit(0)
}

func main() {
    busAddress := "localhost:8080"
    if len(os.Args) > 1 {
        busAddress = os.Args[1]
    }
    
    messageBus := bus.NewBus(busAddress, "actuator_service")
    
    if err := messageBus.Connect(); err != nil {
        fmt.Printf("❌ Failed to connect to bus: %v\n", err)
        os.Exit(1)
    }
    
    service := NewActuatorService(messageBus)
    if err := service.Start(); err != nil {
        fmt.Printf("❌ Service error: %v\n", err)
        os.Exit(1)
    }
}
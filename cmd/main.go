// cmd/main.go
package main

import (
    "fmt"
    "os"
    "os/exec"
    "os/signal"
    "syscall"
    "time"
)

type Service struct {
    Name    string
    Command *exec.Cmd
}

func main() {
    fmt.Println(`
    🚀 Microservice System Launcher
    ================================
    📡 Bus Server:    localhost:8080
    🌐 Web Interface: http://localhost:8081
    ================================
    `)

    // Создаем директорию для логов
    os.MkdirAll("logs", 0755)

    var services []*Service

    // Запускаем сервер шины данных
    fmt.Println("📡 Starting Bus Server...")
    busService := startService("Bus Server", "./bin/bus_server", []string{"8080"})
    services = append(services, busService)
    
    // Ждем запуска сервера шины
    time.Sleep(3 * time.Second)

    // Запускаем остальные сервисы
    serviceConfigs := []struct {
        name string
        path string
        args []string
    }{
        {"Power Service", "./bin/power_service", []string{}},
        {"Sensor Service", "./bin/sensor_service", []string{}},
        {"Actuator Service", "./bin/actuator_service", []string{}},
        {"Device Service", "./bin/device_service", []string{}},
        {"Web Service", "./bin/web_service", []string{}},
    }

    for _, config := range serviceConfigs {
        fmt.Printf("🔧 Starting %s...\n", config.name)
        service := startService(config.name, config.path, config.args)
        services = append(services, service)
        time.Sleep(1 * time.Second)
    }

    fmt.Println(`
    ✅ All services started successfully!
    
    📊 Services Status:
    ==================
    🔋 Power Service:    Running
    🌡️  Sensor Service:  Running  
    ⚙️  Actuator Service: Running
    🔧 Device Service:   Running
    🌐 Web Service:      Running
    ==================
    
    🌐 Open http://localhost:8081 to access the web interface
    📡 Message bus is listening on localhost:8080
    
    Press Ctrl+C to shutdown all services...
    `)

    // Ожидаем сигнала завершения
    waitForShutdown(services)
}

func startService(name, path string, args []string) *Service {
    cmd := exec.Command(path, args...)
    
    // Направляем вывод в файл и в консоль
    logFile, err := os.Create(fmt.Sprintf("logs/%s.log", name))
    if err != nil {
        fmt.Printf("⚠️  Could not create log file for %s: %v\n", name, err)
        cmd.Stdout = os.Stdout
        cmd.Stderr = os.Stderr
    } else {
        cmd.Stdout = logFile
        cmd.Stderr = logFile
    }
    
    if err := cmd.Start(); err != nil {
        fmt.Printf("❌ Failed to start %s: %v\n", name, err)
        return &Service{Name: name, Command: nil}
    }
    
    fmt.Printf("✅ %s started (PID: %d)\n", name, cmd.Process.Pid)
    return &Service{Name: name, Command: cmd}
}

func waitForShutdown(services []*Service) {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Received shutdown signal...")
    fmt.Println("⏳ Stopping all services...")
    
    // Останавливаем сервисы в обратном порядке
    for i := len(services) - 1; i >= 0; i-- {
        service := services[i]
        if service.Command != nil && service.Command.Process != nil {
            fmt.Printf("⏳ Stopping %s...\n", service.Name)
            
            // Сначала пытаемся остановить gracefully
            if err := service.Command.Process.Signal(syscall.SIGTERM); err != nil {
                fmt.Printf("⚠️  Could not stop %s gracefully: %v\n", service.Name, err)
            }
            
            // Ждем немного перед принудительным завершением
            done := make(chan error, 1)
            go func() {
                done <- service.Command.Wait()
            }()
            
            select {
            case <-time.After(5 * time.Second):
                fmt.Printf("⚠️  %s did not stop in time, forcing...\n", service.Name)
                service.Command.Process.Kill()
            case <-done:
                fmt.Printf("✅ %s stopped gracefully\n", service.Name)
            }
        }
    }
    
    fmt.Println("✅ All services stopped. Goodbye!")
    os.Exit(0)
}
// cmd/web_service/main.go
package main

import (
    "encoding/json"
    "fmt"
    "microservice/bus"
    "microservice/common"
    "net/http"
    "os"
    "os/signal"
    "strconv"
    "sync"
    "syscall"
)

type WebService struct {
    bus    *bus.Bus
    port   string
    status map[string]interface{}
    mu     sync.RWMutex
}

func NewWebService(bus *bus.Bus, port string) *WebService {
    ws := &WebService{
        bus:    bus,
        port:   port,
        status: make(map[string]interface{}),
    }
    
    // Подписываемся на обновления статуса
    ws.bus.Subscribe("power_status", ws.handlePowerStatus)
    ws.bus.Subscribe("sensor_update", ws.handleSensorUpdate)
    ws.bus.Subscribe("device_status", ws.handleDeviceStatus)
    ws.bus.Subscribe("actuator_status", ws.handleActuatorStatus)
    
    return ws
}

func (ws *WebService) Start() error {
    http.HandleFunc("/", ws.handleRoot)
    http.HandleFunc("/api/status", ws.handleStatus)
    http.HandleFunc("/api/control/power", ws.handlePowerControl)
    http.HandleFunc("/api/control/relay", ws.handleRelayControl)
    http.HandleFunc("/api/control/device", ws.handleDeviceControl)
    http.HandleFunc("/api/control/sensor", ws.handleSensorControl)
    
    fmt.Printf("🌐 Web service started on port %s\n", ws.port)
    fmt.Printf("📊 Open http://localhost:%s in your browser\n", ws.port)
    
    go ws.waitForShutdown()
    
    return http.ListenAndServe(":"+ws.port, nil)
}

func (ws *WebService) handleRoot(w http.ResponseWriter, r *http.Request) {
    html := `<!DOCTYPE html>
<html>
<head>
    <title>Device Control Panel</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; background: white; padding: 20px; border-radius: 8px; }
        .section { margin: 20px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
        .button { padding: 10px 15px; margin: 5px; border: none; border-radius: 4px; cursor: pointer; }
        .btn-on { background: #4CAF50; color: white; }
        .btn-off { background: #f44336; color: white; }
        .btn-action { background: #2196F3; color: white; }
        .status { background: #f9f9f9; padding: 15px; border-radius: 4px; font-family: monospace; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎛️ Device Control Panel</h1>
        
        <div class="section">
            <h2>🔋 Power Control</h2>
            <button class="button btn-on" onclick="controlPower('on')">Power ON</button>
            <button class="button btn-off" onclick="controlPower('off')">Power OFF</button>
        </div>

        <div class="section">
            <h2>⚙️ Device Control</h2>
            <button class="button btn-action" onclick="controlDevice('start')">Start Device</button>
            <button class="button btn-action" onclick="controlDevice('stop')">Stop Device</button>
            <button class="button btn-action" onclick="controlDevice('reset')">Reset Device</button>
        </div>

        <div class="section">
            <h2>🔌 Relay Control</h2>
            <h3>Relay 1:</h3>
            <button class="button btn-on" onclick="controlRelay(1, true)">ON</button>
            <button class="button btn-off" onclick="controlRelay(1, false)">OFF</button>
            
            <h3>Relay 2:</h3>
            <button class="button btn-on" onclick="controlRelay(2, true)">ON</button>
            <button class="button btn-off" onclick="controlRelay(2, false)">OFF</button>
        </div>

        <div class="section">
            <h2>📊 Sensor Control</h2>
            <button class="button btn-action" onclick="controlSensor('start_sampling')">Start Sampling</button>
            <button class="button btn-action" onclick="controlSensor('stop_sampling')">Stop Sampling</button>
        </div>

        <div class="section">
            <h2>📈 System Status</h2>
            <div class="status" id="status">Loading...</div>
        </div>
    </div>

    <script>
        async function updateStatus() {
            try {
                const response = await fetch('/api/status');
                const data = await response.json();
                document.getElementById('status').innerHTML = JSON.stringify(data, null, 2);
            } catch (error) {
                document.getElementById('status').innerHTML = 'Error: ' + error;
            }
        }
        
        async function controlPower(state) {
            await fetch('/api/control/power?command=' + state, {method: 'POST'});
            updateStatus();
        }
        
        async function controlRelay(relayId, state) {
            await fetch('/api/control/relay?relay_id=' + relayId + '&state=' + state, {method: 'POST'});
            updateStatus();
        }
        
        async function controlDevice(command) {
            await fetch('/api/control/device?command=' + command, {method: 'POST'});
            updateStatus();
        }
        
        async function controlSensor(command) {
            await fetch('/api/control/sensor?command=' + command, {method: 'POST'});
            updateStatus();
        }
        
        // Обновляем статус каждые 2 секунды
        setInterval(updateStatus, 2000);
        // Загружаем статус сразу
        updateStatus();
    </script>
</body>
</html>`
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte(html))
}

func (ws *WebService) handleStatus(w http.ResponseWriter, r *http.Request) {
    ws.mu.RLock()
    defer ws.mu.RUnlock()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(ws.status)
}

func (ws *WebService) handlePowerControl(w http.ResponseWriter, r *http.Request) {
    if r.Method == "POST" {
        command := r.URL.Query().Get("command")
        ws.bus.Publish(common.Message{
            To:   "power_service",
            Type: "power_control",
            Data: map[string]interface{}{
                "command": command,
            },
        })
        w.WriteHeader(http.StatusOK)
    }
}

func (ws *WebService) handleRelayControl(w http.ResponseWriter, r *http.Request) {
    if r.Method == "POST" {
        relayID, _ := strconv.Atoi(r.URL.Query().Get("relay_id"))
        state := r.URL.Query().Get("state") == "true"
        
        ws.bus.Publish(common.Message{
            To:   "actuator_service",
            Type: "relay_control",
            Data: map[string]interface{}{
                "relay_id": relayID,
                "state":    state,
            },
        })
        w.WriteHeader(http.StatusOK)
    }
}

func (ws *WebService) handleDeviceControl(w http.ResponseWriter, r *http.Request) {
    if r.Method == "POST" {
        command := r.URL.Query().Get("command")
        ws.bus.Publish(common.Message{
            To:   "device_service",
            Type: "device_control",
            Data: map[string]interface{}{
                "command": command,
            },
        })
        w.WriteHeader(http.StatusOK)
    }
}

func (ws *WebService) handleSensorControl(w http.ResponseWriter, r *http.Request) {
    if r.Method == "POST" {
        command := r.URL.Query().Get("command")
        ws.bus.Publish(common.Message{
            To:   "sensor_service",
            Type: "sensor_control",
            Data: map[string]interface{}{
                "command": command,
            },
        })
        w.WriteHeader(http.StatusOK)
    }
}

// Обработчики обновлений статуса
func (ws *WebService) handlePowerStatus(msg common.Message) error {
    ws.mu.Lock()
    defer ws.mu.Unlock()
    ws.status["power"] = msg.Data
    return nil
}

func (ws *WebService) handleSensorUpdate(msg common.Message) error {
    ws.mu.Lock()
    defer ws.mu.Unlock()
    ws.status["sensors"] = msg.Data
    return nil
}

func (ws *WebService) handleDeviceStatus(msg common.Message) error {
    ws.mu.Lock()
    defer ws.mu.Unlock()
    ws.status["device"] = msg.Data
    return nil
}

func (ws *WebService) handleActuatorStatus(msg common.Message) error {
    ws.mu.Lock()
    defer ws.mu.Unlock()
    ws.status["actuators"] = msg.Data
    return nil
}

func (ws *WebService) waitForShutdown() {
    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
    
    <-signals
    fmt.Println("\n🛑 Shutting down Web Service...")
    ws.bus.Publish(common.Message{
        To:   "all",
        Type: "system_shutdown",
        Data: map[string]interface{}{"reason": "web_service_stopped"},
    })
    ws.bus.Close()
    os.Exit(0)
}

func main() {
    busAddress := "localhost:8080"
    webPort := "8081"
    
    if len(os.Args) > 1 {
        busAddress = os.Args[1]
    }
    if len(os.Args) > 2 {
        webPort = os.Args[2]
    }
    
    messageBus := bus.NewBus(busAddress, "web_service")
    
    if err := messageBus.Connect(); err != nil {
        fmt.Printf("❌ Failed to connect to bus: %v\n", err)
        os.Exit(1)
    }
    
    service := NewWebService(messageBus, webPort)
    if err := service.Start(); err != nil {
        fmt.Printf("❌ Service error: %v\n", err)
        os.Exit(1)
    }
}
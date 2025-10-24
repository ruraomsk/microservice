// common/types.go
package common

import "time"

type Message struct {
    From      string      `json:"from"`
    To        string      `json:"to"`
    Type      string      `json:"type"`
    Data      interface{} `json:"data"`
    Timestamp int64       `json:"timestamp"`
}

type MessageHandler func(Message) error

type ServiceConfig struct {
    BusAddress   string
    ServiceName  string
    ServicePort  string
    LogLevel     string
}

type PowerStatus struct {
    Status  bool    `json:"status"`
    Voltage float64 `json:"voltage"`
    Current float64 `json:"current"`
}

type SensorData struct {
    Temperature float64 `json:"temperature"`
    Humidity    float64 `json:"humidity"`
    Pressure    float64 `json:"pressure"`
}

type DeviceStatus struct {
    DeviceID  string `json:"device_id"`
    IsRunning bool   `json:"is_running"`
    Mode      string `json:"mode"`
    Uptime    int64  `json:"uptime"`
}
#!/bin/bash
# build_and_run.sh

set -e

echo "🚀 Building and starting Microservice System..."

# Создаем директорию для бинарников
mkdir -p bin

echo "📦 Compiling services..."

# Компилируем все сервисы в бинарники
echo "🔨 Building Bus Server..."
go build -o bin/bus_server cmd/bus_server/main.go

echo "🔨 Building Power Service..."
go build -o bin/power_service cmd/power_service/main.go

echo "🔨 Building Sensor Service..."
go build -o bin/sensor_service cmd/sensor_service/main.go

echo "🔨 Building Actuator Service..."
go build -o bin/actuator_service cmd/actuator_service/main.go

echo "🔨 Building Device Service..."
go build -o bin/device_service cmd/device_service/main.go

echo "🔨 Building Web Service..."
go build -o bin/web_service cmd/web_service/main.go

echo "🔨 Building Main Launcher..."
go build -o bin/main cmd/main.go

echo "✅ All services compiled successfully!"

# Даем права на выполнение
chmod +x bin/*

echo "🚀 Starting system..."
./bin/main
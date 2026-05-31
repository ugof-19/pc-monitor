# PC Monitor E-Ink

USB-powered e-ink device displaying real-time CPU/Memory/GPU/Disk stats via WiFi.

## Hardware

- ESP32-WROOM-32
- 2.9" e-ink display (296x128)
- USB-C power

## Build

### Backend (Go)

```bash
cd backend
go build -o pcm .
./pcm
```

### Firmware (PlatformIO)

```bash
cd firmware
pio run --target upload
```

## API Endpoints

- `GET /api/status` - Returns system status JSON
- `GET /api/config` - Returns current config
- `POST /api/config` - Updates config (JSON body)
- `GET /health` - Health check

## Configuration

Edit `firmware/src/config.h` with your WiFi SSID/password and server IP.
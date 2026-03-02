# 🌤️ Weather CLI

A command-line tool built with Go to check the current weather and forecasts for any city in the world.

> This project was built to get familiar with Go, REST APIs, and CLI development using the Cobra framework.

---

## 🚀 Tech Stack

- **[Go](https://go.dev/)** — Main programming language
- **[Cobra](https://github.com/spf13/cobra)** — CLI framework
- **[Open-Meteo](https://open-meteo.com/)** — Free weather API, no API key required
- **[Open-Meteo Geocoding](https://open-meteo.com/en/docs/geocoding-api)** — Converts city names to coordinates
- **[fatih/color](https://github.com/fatih/color)** — Colored terminal output

---

## 📁 Project Structure

```
weather-cli/
├── main.go
├── go.mod
├── cmd/
│   ├── root.go
│   └── get.go
└── services/
    ├── geocoding.go
    └── weather.go
```

---

## ⚙️ Getting Started

### Prerequisites

- [Go 1.21+](https://go.dev/dl/) installed

### Installation

```bash
# Clone the repository
git clone https://github.com/your-username/weather-cli.git
cd weather-cli

# Install dependencies
go mod tidy

# Run directly
go run main.go get "São Paulo"

# Or build a binary
go build -o weather main.go
```

---

## 💻 Usage

### Basic usage

```bash
# Current weather
./weather get "São Paulo"

# Forecast for the next N days (max 7)
./weather get "London" --days 5

# Using shorthand flag
./weather get "Tokyo" -d 7
```

### Install globally (Linux/Mac)

```bash
sudo mv weather /usr/local/bin/
weather get "Paris"
```

---

## 📡 Commands

| Command | Description |
|---------|-------------|
| `weather get [city]` | Get weather for a city |
| `weather get [city] --days N` | Get forecast for N days (1-7) |
| `weather --help` | Show help |

---

## 🖥️ Output Example

```
🔍 Searching for London...

📍 London, United Kingdom
─────────────────────────────────
🌡️  Temperature:  12.3°C
🌡️  Feels like:   10.1°C
💧 Humidity:     82%
🌤️  Condition:    🌧️  Rainy

📅 Forecast:
─────────────────────────────────
📆 2026-03-01
   🌧️  Rainy
   🌡️  Max: 13.0°C  Min: 9.2°C
   🌧️  Rain chance: 80%

📆 2026-03-02
   🌤️  Partly cloudy
   🌡️  Max: 14.5°C  Min: 8.8°C
   🌧️  Rain chance: 30%
```

---

## 🌍 Weather Conditions

| Code | Description |
|------|-------------|
| 0 | ☀️ Clear sky |
| 1-3 | 🌤️ Partly cloudy |
| 45-48 | 🌫️ Foggy |
| 51-59 | 🌦️ Drizzle |
| 61-69 | 🌧️ Rainy |
| 71-79 | ❄️ Snowy |
| 80-82 | 🌧️ Rain showers |
| 85-86 | 🌨️ Snow showers |
| 95-99 | ⛈️ Thunderstorm |

---

## 📚 What I Learned

- Building CLI tools with Cobra including commands, flags, and shorthands
- Consuming external REST APIs in Go
- Structuring a Go project with services and commands
- Working with JSON responses and parallel data arrays
- Compiling Go binaries for distribution
- Adding colored output to the terminal
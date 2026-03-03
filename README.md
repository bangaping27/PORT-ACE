# 🎯 PORTACE v1.2.0
> **The Intelligent Port Manager for Modern Developers.**

PORTACE is a high-performance Windows System Tray utility designed to manage active network ports with surgical precision. It bridges the gap between manual process management and automated AI workflows.

![PORTACE Hero](screenshot.png)

## ✨ Value Proposition

Traditional port managers are just lists. **PORTACE** is a workspace assistant:
- **Zero Friction:** Kill stubborn processes instantly without opening a terminal.
- **Context Aware:** Automatically detects Docker containers and maps them to host ports.
- **AI-Native:** Features a built-in MCP (Model Context Protocol) server, allowing LLMs (like Claude, GPT-4) to see and manage your ports.
- **Ultra Lightweight:** Written in Go. Uses <15MB RAM. No bloat. No dependencies.

---

## 🚀 Quick Start

### For Users (Download)
1. Download the latest `portace.exe` from [PORT-ACE Repository](https://github.com/bangaping27/PORT-ACE).
2. Run as Administrator (required for killing processes).
3. Access everything from your System Tray.

### For Developers (Build)
Ensure you have Go 1.22+ and `go-winres` installed.

```bash
# Clone & Setup
git clone https://github.com/bangaping27/PORT-ACE.git
cd PORT-ACE
go mod tidy

# Generate Windows Resources (Icon/Manifest)
go-winres make

# Build for Production
go build -ldflags="-H windowsgui -s -w" -o portace.exe
```

---

## 🏗️ Architecture Overview

PORTACE is built with a modular Go architecture designed for safety and speed.

### Core Components:
- **Scanner Engine:** Utilizes `gopsutil` and native syscalls to monitor TCP/UDP states.
- **Docker Bridge:** Periodically polls the Docker socket to correlate PIDs with container names.
- **MCP Server:** An embedded JSON-RPC/HTTP server that exposes an interface for AI Agents.
- **Tray UI:** A non-blocking event loop managing the Windows native system tray menu.

### Data Flow:
```mermaid
graph LR
    OS[Windows Out] --> Scanner[Scanner Engine]
    Docker[Docker Desktop] --> Bridge[Docker Bridge]
    Scanner --> UI[Tray UI]
    Bridge --> UI
    UI --> Actions[Kill Process / Copy]
    Agent[AI Agent] <--> MCP[MCP Server]
    MCP <--> UI
```

---

## 🛠️ MCP Interface (AI Ready)

Automatically enabled on port `47474`.
- `GET /list`: Returns JSON of all active ports and owners.
- `POST /kill`: Terminate a specific port or PID.

---

## 📜 License
This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

---

Hand-crafted with ❤️ by [Rafli Anggoro](https://raflianggoro.id)

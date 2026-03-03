package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"

	"portbar/scanner"
)

const MCP_PORT = 47474

func StartServer() {
	http.HandleFunc("/list_ports", listPortsHandler)
	http.HandleFunc("/kill_port", killPortHandler)

	addr := fmt.Sprintf("127.0.0.1:%d", MCP_PORT)
	log.Printf("Starting MCP server on %s", addr)
	
	go func() {
		err := http.ListenAndServe(addr, nil)
		if err != nil {
			log.Printf("MCP Server failed: %v", err)
		}
	}()
}

func listPortsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ports, err := scanner.GetActivePorts()
	if err != nil {
		http.Error(w, "Error scanning ports", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ports)
}

func killPortHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Port  uint32 `json:"port"`
		Force bool   `json:"force"`
	}

	// Try query param first for backward compatibility
	portQuery := r.URL.Query().Get("port")
	if portQuery != "" {
		p, _ := strconv.Atoi(portQuery)
		payload.Port = uint32(p)
	} else {
		// Try JSON body
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}
	}

	if payload.Port == 0 {
		http.Error(w, "Missing 'port'", http.StatusBadRequest)
		return
	}

	if payload.Port == MCP_PORT {
		http.Error(w, "Cannot kill MCP server port (whitelisted)", http.StatusForbidden)
		return
	}

	ports, err := scanner.GetActivePorts()
	if err != nil {
		http.Error(w, "Error scanning ports", http.StatusInternalServerError)
		return
	}

	var target *scanner.PortProcess
	for i := range ports {
		if ports[i].Port == payload.Port {
			target = &ports[i]
			break
		}
	}

	if target == nil {
		http.Error(w, "Port not found or not active", http.StatusNotFound)
		return
	}

	if target.Whitelisted {
		http.Error(w, "Target process is whitelisted and cannot be killed", http.StatusForbidden)
		return
	}

	cmdArgs := []string{"/PID", fmt.Sprintf("%d", target.Pid)}
	if payload.Force {
		cmdArgs = append([]string{"/F"}, cmdArgs...)
	}

	cmd := exec.Command("taskkill", cmdArgs...)
	err = cmd.Run()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to kill PID %d: %v", target.Pid, err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"killed_port": payload.Port,
		"pid":         target.Pid,
		"name":        target.Name,
	})
}

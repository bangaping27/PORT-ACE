package scanner

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

type PortProcess struct {
	Port        uint32 `json:"port"`
	Pid         int32  `json:"pid"`
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Status      string `json:"status"`
	IsDocker    bool   `json:"is_docker"`
	Container   string `json:"container"`
	Category    string `json:"category"`
	Whitelisted bool   `json:"whitelisted"`
}

var WhitelistedPIDs = map[int32]bool{
	0: true, // System Idle
	4: true, // System
}

func isWhitelisted(pid int32, port uint32) bool {
	if WhitelistedPIDs[pid] {
		return true
	}
	// MCP Port protection
	if port == 47474 {
		return true
	}
	return false
}

func getDockerPorts() map[uint32]string {
	// Execute `docker ps --format "{{.ID}}|{{.Names}}|{{.Ports}}"`
	cmd := exec.Command("docker", "ps", "--format", "{{.ID}}|{{.Names}}|{{.Ports}}")
	out, err := cmd.Output()
	dockerMap := make(map[uint32]string)

	if err != nil {
		return dockerMap // Docker might not be installed or running
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) >= 3 {
			name := parts[1]
			portsRaw := parts[2]
			// Ports format usually looks like: 0.0.0.0:80->80/tcp, :::80->80/tcp
			portMappings := strings.Split(portsRaw, ",")
			for _, pmap := range portMappings {
				// extract 0.0.0.0:80->
				if strings.Contains(pmap, "->") {
					hostPart := strings.Split(pmap, "->")[0]
					hostTokens := strings.Split(hostPart, ":")
					if len(hostTokens) > 1 {
						portStr := hostTokens[len(hostTokens)-1]
						if port, err := strconv.Atoi(portStr); err == nil {
							dockerMap[uint32(port)] = name
						}
					}
				}
			}
		}
	}

	return dockerMap
}

func categorize(name string) string {
	lower := strings.ToLower(name)
	switch lower {
	case "node.exe", "python.exe", "php.exe", "ruby.exe", "deno.exe", "go.exe", "java.exe":
		return "Dev Tools"
	case "redis-server.exe", "postgres.exe", "mysqld.exe", "nginx.exe", "apache.exe", "httpd.exe":
		return "Infrastructure"
	default:
		return "Unknown"
	}
}

func GetActivePorts() ([]PortProcess, error) {
	connections, err := net.Connections("all")
	if err != nil {
		return nil, err
	}

	dockerPorts := getDockerPorts()
	var results []PortProcess
	seen := make(map[string]bool)

	for _, conn := range connections {
		// Filter by LISTEN for TCP, or empty/NONE for UDP
		if conn.Status != "LISTEN" && conn.Status != "NONE" && conn.Status != "" {
			continue
		}

		// Check if it's a local address
		ip := conn.Laddr.IP
		if ip != "0.0.0.0" && ip != "127.0.0.1" && ip != "::" && ip != "::1" && ip != "" {
			continue
		}

		key := fmt.Sprintf("%d:%d", conn.Pid, conn.Laddr.Port)
		if seen[key] {
			continue
		}
		seen[key] = true

		if conn.Laddr.Port == 0 {
			continue
		}

		var name string
		if conn.Pid > 0 {
			p, err := process.NewProcess(conn.Pid)
			if err == nil {
				name, _ = p.Name()
			}
		}

		if name == "" {
			if conn.Pid == 0 {
				name = "System Idle"
			} else if conn.Pid == 4 {
				name = "System"
			} else {
				name = "Unknown"
			}
		}

		isDocker := false
		containerName := ""
		if cname, ok := dockerPorts[conn.Laddr.Port]; ok {
			isDocker = true
			containerName = cname
		}

		category := categorize(name)
		protocol := "TCP"
		if conn.Type == 2 {
			protocol = "UDP"
		}

		results = append(results, PortProcess{
			Port:        conn.Laddr.Port,
			Pid:         conn.Pid,
			Name:        name,
			Protocol:    protocol,
			Status:      conn.Status,
			IsDocker:    isDocker,
			Container:   containerName,
			Category:    category,
			Whitelisted: isWhitelisted(conn.Pid, conn.Laddr.Port),
		})
	}

	return results, nil
}

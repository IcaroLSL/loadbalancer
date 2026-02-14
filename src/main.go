package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Server struct {
	IP          string `json:"ip"`
	Connections int    `json:"connections"`
}

type LoadBalancer struct {
	mu      sync.Mutex
	servers []Server
}

func NewLoadBalancer(ips []string) *LoadBalancer {
	servers := make([]Server, 0, len(ips))
	for _, ip := range ips {
		servers = append(servers, Server{IP: ip, Connections: 0})
	}
	return &LoadBalancer{servers: servers}
}

func (lb *LoadBalancer) leastLoadedServer() *Server {
	if len(lb.servers) == 0 {
		return nil
	}

	selected := 0
	minConnections := lb.servers[0].Connections
	for i := 1; i < len(lb.servers); i++ {
		if lb.servers[i].Connections < minConnections {
			minConnections = lb.servers[i].Connections
			selected = i
		}
	}
	lb.servers[selected].Connections++
	return &lb.servers[selected]
}

func (lb *LoadBalancer) releaseConnection(ip string) (Server, bool) {
	for i := range lb.servers {
		if lb.servers[i].IP == ip {
			if lb.servers[i].Connections > 0 {
				lb.servers[i].Connections--
			}
			return lb.servers[i], true
		}
	}
	return Server{}, false
}

func (lb *LoadBalancer) totalConnections() int {
	total := 0
	for _, s := range lb.servers {
		total += s.Connections
	}
	return total
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func validateIPs(ips []string) error {
	if len(ips) == 0 {
		return fmt.Errorf("at least one backend IP must be provided")
	}

	for _, ip := range ips {
		if net.ParseIP(ip) == nil {
			return fmt.Errorf("invalid IP: %q", ip)
		}
	}
	return nil
}

func main() {
	port := flag.Int("port", 8000, "Load balancer port")
	flag.Parse()
	ips := flag.Args()

	if err := validateIPs(ips); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Usage: go run ./src <ip1> <ip2> [ipN...] [--port 8000]\n")
		os.Exit(1)
	}

	lb := NewLoadBalancer(ips)
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"service":       "Job Load Balancer",
			"algorithm":     "Least Connections",
			"total_servers": len(lb.servers),
		})
	})

	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		lb.mu.Lock()
		defer lb.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"servers":           lb.servers,
			"total_connections": lb.totalConnections(),
		})
	})

	mux.HandleFunc("/balance/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/balance/")

		lb.mu.Lock()
		server := lb.leastLoadedServer()
		lb.mu.Unlock()

		if server == nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "no backend servers configured"})
			return
		}

		targetURL := "http://" + server.IP
		if path != "" {
			targetURL += "/" + path
		}
		if query := r.URL.RawQuery; query != "" {
			targetURL += "?" + query
		}

		w.Header().Set("X-Balanced-To", server.IP)
		http.Redirect(w, r, targetURL, http.StatusTemporaryRedirect)
	})

	mux.HandleFunc("/liberation/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		ip := strings.TrimPrefix(r.URL.Path, "/liberation/")
		if net.ParseIP(ip) == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid IP"})
			return
		}

		lb.mu.Lock()
		server, ok := lb.releaseConnection(ip)
		lb.mu.Unlock()

		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("server %s not found in the pool", ip)})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"message": fmt.Sprintf("Connection released on %s", ip),
			"server":  server,
		})
	})

	addr := ":" + strconv.Itoa(*port)
	log.Printf("Load Balancer starting on port %d", *port)
	log.Printf("Servers in the pool: %v", ips)
	log.Fatal(http.ListenAndServe(addr, mux))
}

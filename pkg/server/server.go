package server

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"tiramisu/pkg/config"
)

type Server struct {
	config   *config.Config
	agentMap map[string][]string
}

func NewServer(config *config.Config) *Server {

	mapOfAgents := make(map[string][]string)

	for _, agent := range config.Spec.Agents {
		// encodedAgentName := base64.StdEncoding.EncodeToString([]byte(agent.Name))
		mapOfAgents[agent.Name] = agent.AllowedDomains
	}

	return &Server{
		config:   config,
		agentMap: mapOfAgents,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	proxyAuthHeader := r.Header.Get("Proxy-Authorization")
	if proxyAuthHeader == "" {
		http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
		return
	}

	// Remove the prefix from the header
	proxyAuthHeader = strings.TrimPrefix(proxyAuthHeader, "Basic ")

	// Decode the base64 encoded agent name
	decodedCreds, err := base64.StdEncoding.DecodeString(proxyAuthHeader)
	if err != nil {
		http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
		return
	}

	agentName := string(decodedCreds)
	an := strings.Split(agentName, ":")[0]

	log.Printf("Agent name: %s", an)

	allowedRoutes, exists := s.agentMap[string(an)]
	if !exists {
		http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
		return
	}

	log.Printf("Host: %s, url.Host: %s, url.Rar.Host: %s", r.Host, r.URL.Host, r.URL.Hostname())
	log.Printf("Path: %s, url.RawPath: %s", r.URL.Path, r.URL.RawPath)
	p := r.URL.RawPath

	// Check the domain and path that the request is for
	allowed := false
	for _, ar := range allowedRoutes {
		log.Printf("Comparing %s to %s", fmt.Sprintf("%s%s", r.URL.Hostname(), p), ar)
		if strings.HasPrefix(fmt.Sprintf("%s%s", r.URL.Hostname(), p), ar) {
			allowed = true
			break
		}
	}

	log.Printf("Allowed: %t", allowed)
	if !allowed {
		http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodConnect {
		upstreamConn, err := net.Dial("tcp", r.Host)
		if err != nil {
			log.Printf("Error dialing upstream %s", err)
			http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
			return
		}
		defer upstreamConn.Close()

		w.WriteHeader(http.StatusOK)

		hijacker, ok := w.(http.Hijacker)
		if !ok {
			log.Printf("Error hijacking connection")
			http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
			return
		}

		downstreamConn, _, err := hijacker.Hijack()
		if err != nil {
			log.Printf("Error hijacking connection")
			http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
			return
		}
		defer downstreamConn.Close()

		go transfer(upstreamConn, downstreamConn)
		transfer(downstreamConn, upstreamConn)

		return
	}

	// If allowed, create single host reverse proxy
	u, err := url.Parse(r.Host)
	if err != nil {
		log.Printf("Error parsing url %s", err)
		http.Error(w, "API calls to this route are not permitted", http.StatusUnauthorized)
		return
	}

	log.Printf("Proxying request to %s", u.String())
	proxy := httputil.NewSingleHostReverseProxy(u)
	proxy.ServeHTTP(w, r)
}

func (s *Server) Start() error {
	err := http.ListenAndServe(fmt.Sprintf(":%d", s.config.Spec.Port), s)
	if err != nil {
		return err
	}

	return nil
}

func transfer(dst io.WriteCloser, src io.ReadCloser) {
	defer dst.Close()
	defer src.Close()
	io.Copy(dst, src)
}

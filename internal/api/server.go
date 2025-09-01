package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gocontainer/internal/config"
	"github.com/gocontainer/internal/logger"
	"github.com/gocontainer/pkg/container"
	"github.com/gorilla/mux"
)

type Server struct {
	config *config.Config
	log    logger.Logger
	router *mux.Router
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewServer(cfg *config.Config, log logger.Logger) *Server {
	s := &Server{
		config: cfg,
		log:    log,
		router: mux.NewRouter(),
	}
	
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	api := s.router.PathPrefix("/api/v1").Subrouter()
	
	// Container operations
	api.HandleFunc("/containers", s.listContainers).Methods("GET")
	api.HandleFunc("/containers", s.createContainer).Methods("POST")
	api.HandleFunc("/containers/{id}", s.getContainer).Methods("GET")
	api.HandleFunc("/containers/{id}/start", s.startContainer).Methods("POST")
	api.HandleFunc("/containers/{id}/stop", s.stopContainer).Methods("POST")
	api.HandleFunc("/containers/{id}/remove", s.removeContainer).Methods("DELETE")
	
	// Image operations
	api.HandleFunc("/images", s.listImages).Methods("GET")
	api.HandleFunc("/images/pull", s.pullImage).Methods("POST")
	api.HandleFunc("/images/{id}", s.removeImage).Methods("DELETE")
	
	// System operations
	api.HandleFunc("/version", s.getVersion).Methods("GET")
	api.HandleFunc("/info", s.getSystemInfo).Methods("GET")
	
	// Middleware
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.corsMiddleware)
}

func (s *Server) Start(addr string) error {
	s.log.Info("Starting API server", "address", addr)
	
	srv := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	return srv.ListenAndServe()
}

func (s *Server) listContainers(w http.ResponseWriter, r *http.Request) {
	containers := []container.ContainerInfo{
		{
			ID:      "test123",
			Name:    "test-container",
			Image:   "ubuntu:latest",
			Status:  container.StatusRunning,
			Created: time.Now().Add(-time.Hour),
		},
	}
	
	s.writeJSON(w, containers)
}

func (s *Server) createContainer(w http.ResponseWriter, r *http.Request) {
	var opts container.CreateOptions
	if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}
	
	// Create container (mock implementation)
	containerInfo := container.ContainerInfo{
		ID:      "new123",
		Name:    opts.Name,
		Image:   opts.Image,
		Status:  container.StatusCreated,
		Created: time.Now(),
		Command: opts.Command,
	}
	
	w.WriteHeader(http.StatusCreated)
	s.writeJSON(w, containerInfo)
}

func (s *Server) getContainer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	// Mock response
	containerInfo := container.ContainerInfo{
		ID:      id,
		Name:    "mock-container",
		Image:   "ubuntu:latest",
		Status:  container.StatusRunning,
		Created: time.Now().Add(-time.Hour),
	}
	
	s.writeJSON(w, containerInfo)
}

func (s *Server) startContainer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	s.log.Info("Starting container", "id", id)
	
	// Mock implementation
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) stopContainer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	s.log.Info("Stopping container", "id", id)
	
	// Mock implementation
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeContainer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	s.log.Info("Removing container", "id", id)
	
	// Mock implementation
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listImages(w http.ResponseWriter, r *http.Request) {
	images := []map[string]interface{}{
		{
			"id":      "img123",
			"name":    "ubuntu",
			"tag":     "latest",
			"size":    100 * 1024 * 1024,
			"created": time.Now().Add(-24 * time.Hour),
		},
	}
	
	s.writeJSON(w, images)
}

func (s *Server) pullImage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Image string `json:"image"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}
	
	s.log.Info("Pulling image", "image", req.Image)
	
	// Mock response
	response := map[string]interface{}{
		"status": "success",
		"image":  req.Image,
		"id":     "img456",
	}
	
	s.writeJSON(w, response)
}

func (s *Server) removeImage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	s.log.Info("Removing image", "id", id)
	
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	version := map[string]interface{}{
		"version":    "1.0.0",
		"git_commit": "dev",
		"go_version": "go1.21",
		"os":         "linux",
		"arch":       "amd64",
	}
	
	s.writeJSON(w, version)
}

func (s *Server) getSystemInfo(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"containers_running": 0,
		"containers_paused":  0,
		"containers_stopped": 0,
		"images":            1,
		"storage_driver":    "overlay2",
		"kernel_version":    "5.4.0",
		"operating_system":  "Linux",
		"architecture":      "x86_64",
	}
	
	s.writeJSON(w, info)
}

func (s *Server) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	response := ErrorResponse{
		Error:   err.Error(),
		Code:    status,
		Message: message,
	}
	
	json.NewEncoder(w).Encode(response)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		
		s.log.Info("API request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", duration,
			"remote_addr", r.RemoteAddr,
		)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

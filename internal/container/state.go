package container

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gocontainer/internal/config"
	"github.com/gocontainer/internal/logger"
)

type StateManager struct {
	config     *config.Config
	log        logger.Logger
	containers map[string]*ContainerState
	mutex      sync.RWMutex
}

type ContainerState struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Image       string            `json:"image"`
	Status      Status            `json:"status"`
	Created     time.Time         `json:"created"`
	Started     *time.Time        `json:"started,omitempty"`
	Finished    *time.Time        `json:"finished,omitempty"`
	ExitCode    int               `json:"exit_code"`
	Pid         int               `json:"pid"`
	Command     []string          `json:"command"`
	Environment []string          `json:"environment"`
	Labels      map[string]string `json:"labels"`
	RootfsPath  string            `json:"rootfs_path"`
	LogPath     string            `json:"log_path"`
}

func NewStateManager(cfg *config.Config, log logger.Logger) *StateManager {
	return &StateManager{
		config:     cfg,
		log:        log,
		containers: make(map[string]*ContainerState),
	}
}

func (sm *StateManager) CreateContainer(opts *CreateOptions) (*ContainerState, error) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	containerID := generateContainerID()
	
	state := &ContainerState{
		ID:          containerID,
		Name:        opts.Name,
		Image:       opts.Image,
		Status:      StatusCreated,
		Created:     time.Now(),
		Command:     opts.Command,
		Environment: opts.Env,
		Labels:      opts.Labels,
		RootfsPath:  filepath.Join(sm.config.Runtime.Root, "containers", containerID, "rootfs"),
		LogPath:     filepath.Join(sm.config.Runtime.Root, "containers", containerID, "container.log"),
	}
	
	sm.containers[containerID] = state
	
	// Persist state
	if err := sm.saveState(state); err != nil {
		return nil, fmt.Errorf("failed to save container state: %w", err)
	}
	
	sm.log.Info("Container created", "id", containerID, "name", opts.Name)
	return state, nil
}

func (sm *StateManager) GetContainer(id string) (*ContainerState, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	if state, exists := sm.containers[id]; exists {
		return state, nil
	}
	
	// Try to load from disk
	state, err := sm.loadState(id)
	if err != nil {
		return nil, fmt.Errorf("container not found: %s", id)
	}
	
	sm.containers[id] = state
	return state, nil
}

func (sm *StateManager) UpdateContainer(id string, updates func(*ContainerState)) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	state, exists := sm.containers[id]
	if !exists {
		return fmt.Errorf("container not found: %s", id)
	}
	
	updates(state)
	
	return sm.saveState(state)
}

func (sm *StateManager) ListContainers() []*ContainerState {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	
	containers := make([]*ContainerState, 0, len(sm.containers))
	for _, state := range sm.containers {
		containers = append(containers, state)
	}
	
	return containers
}

func (sm *StateManager) RemoveContainer(id string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	
	delete(sm.containers, id)
	
	// Remove from disk
	statePath := filepath.Join(sm.config.Runtime.Root, "containers", id, "state.json")
	return os.Remove(statePath)
}

func (sm *StateManager) saveState(state *ContainerState) error {
	stateDir := filepath.Join(sm.config.Runtime.Root, "containers", state.ID)
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		return err
	}
	
	statePath := filepath.Join(stateDir, "state.json")
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(statePath, data, 0644)
}

func (sm *StateManager) loadState(id string) (*ContainerState, error) {
	statePath := filepath.Join(sm.config.Runtime.Root, "containers", id, "state.json")
	
	data, err := os.ReadFile(statePath)
	if err != nil {
		return nil, err
	}
	
	var state ContainerState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	
	return &state, nil
}
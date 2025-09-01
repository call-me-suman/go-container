package registry

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gocontainer/internal/logger"
)

type Client struct {
	baseURL string
	log     logger.Logger
	client  *http.Client
}

type Manifest struct {
	SchemaVersion int      `json:"schemaVersion"`
	MediaType     string   `json:"mediaType"`
	Config        Layer    `json:"config"`
	Layers        []Layer  `json:"layers"`
}

type Layer struct {
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	Digest    string `json:"digest"`
}

func NewClient(registry string, log logger.Logger) *Client {
	if registry == "" {
		registry = "https://registry-1.docker.io"
	}
	
	return &Client{
		baseURL: registry,
		log:     log,
		client:  &http.Client{},
	}
}

func (c *Client) PullImage(imageName, tag string) (*Manifest, error) {
	c.log.Info("Pulling image from registry", "image", imageName, "tag", tag)
	
	// Get manifest
	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", c.baseURL, imageName, tag)
	
	req, err := http.NewRequest("GET", manifestURL, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
	
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manifest: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry returned status %d", resp.StatusCode)
	}
	
	var manifest Manifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", err)
	}
	
	c.log.Debug("Retrieved manifest", "layers", len(manifest.Layers))
	
	// Download layers
	for i, layer := range manifest.Layers {
		c.log.Debug("Downloading layer", "index", i, "digest", layer.Digest)
		if err := c.downloadLayer(imageName, layer); err != nil {
			return nil, fmt.Errorf("failed to download layer %s: %w", layer.Digest, err)
		}
	}
	
	return &manifest, nil
}

func (c *Client) downloadLayer(imageName string, layer Layer) error {
	layerURL := fmt.Sprintf("%s/v2/%s/blobs/%s", c.baseURL, imageName, layer.Digest)
	
	resp, err := c.client.Get(layerURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download layer: status %d", resp.StatusCode)
	}
	
	// In a real implementation, you would:
	// 1. Save the layer to storage
	// 2. Verify the digest
	// 3. Extract if it's a tar archive
	
	// For now, just read and discard
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}
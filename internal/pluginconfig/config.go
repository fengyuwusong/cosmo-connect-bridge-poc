package pluginconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Services []ServiceConfig `json:"services"`
	Examples []ExampleConfig `json:"examples"`
}

type ServiceConfig struct {
	Name        string `json:"name"`
	ProtobufDir string `json:"protobuf_dir"`
}

type ExampleConfig struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	FileName    string         `json:"file_name"`
	Payload     ExamplePayload `json:"payload"`
}

type ExamplePayload struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

func LoadConfig(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read plugin config %q: %w", path, err)
	}

	cfg := Config{}
	if err := json.Unmarshal(content, &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal plugin config %q: %w", path, err)
	}

	for i := range cfg.Services {
		cfg.Services[i].ProtobufDir = filepath.Clean(cfg.Services[i].ProtobufDir)
	}

	return cfg, nil
}

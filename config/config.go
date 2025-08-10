// config/config.go
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Network NetworkConfig `yaml:"network"`
	Engine  EngineConfig  `yaml:"engine"`
	Logging LoggingConfig `yaml:"logging"`
}

type NetworkConfig struct {
	Mode              string `yaml:"mode"`
	Port              int    `yaml:"port"`
	Host              string `yaml:"host"`
	Timeout           int    `yaml:"timeout"`
	ReconnectInterval int    `yaml:"reconnectInterval"`
}

type EngineConfig struct {
	Name   string `yaml:"name"`
	Author string `yaml:"author"`
	Debug  bool   `yaml:"debug"`
}

type LoggingConfig struct {
	Level      string `yaml:"level"`
	File       string `yaml:"file"`
	MaxSize    int    `yaml:"maxSize"`
	MaxBackups int    `yaml:"maxBackups"`
}

func Load() (*Config, error) {
	// Standardkonfiguration
	cfg := &Config{
		Network: NetworkConfig{
			Mode:              "master",
			Port:              8080,
			Host:              "localhost",
			Timeout:           30,
			ReconnectInterval: 5,
		},
		Engine: EngineConfig{
			Name:   "Chess Network Bridge",
			Author: "Chess Bridge Developer",
			Debug:  false,
		},
		Logging: LoggingConfig{
			Level:      "info",
			File:       "chess-bridge.log",
			MaxSize:    10,
			MaxBackups: 3,
		},
	}

	// Konfigurationsdatei suchen
	configPaths := []string{
		"config.yaml",
		"config/config.yaml",
		filepath.Join(getExecutableDir(), "config.yaml"),
	}

	var configFile string
	for _, path := range configPaths {
		if _, err := os.Stat(path); err == nil {
			configFile = path
			break
		}
	}

	if configFile == "" {
		// Wenn keine Konfigurationsdatei gefunden wird, Standard-Config verwenden
		return cfg, nil
	}

	// Konfigurationsdatei laden
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("Fehler beim Lesen der Konfigurationsdatei: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("Fehler beim Parsen der Konfigurationsdatei: %w", err)
	}

	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("Ungültige Konfiguration: %w", err)
	}

	return cfg, nil
}

func getExecutableDir() string {
	ex, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(ex)
}

func validate(cfg *Config) error {
	if cfg.Network.Mode != "master" && cfg.Network.Mode != "slave" {
		return fmt.Errorf("ungültiger Netzwerkmodus: %s (erlaubt: master, slave)", cfg.Network.Mode)
	}

	if cfg.Network.Port < 1 || cfg.Network.Port > 65535 {
		return fmt.Errorf("ungültiger Port: %d", cfg.Network.Port)
	}

	if cfg.Network.Host == "" {
		return fmt.Errorf("Host darf nicht leer sein")
	}

	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[cfg.Logging.Level] {
		return fmt.Errorf("ungültiges Log-Level: %s", cfg.Logging.Level)
	}

	return nil
}

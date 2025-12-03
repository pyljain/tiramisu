package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func Load(configPath string) (*Config, error) {
	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(configBytes, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

type Config struct {
	Version string `yaml:"version"`
	Kind    string `yaml:"kind"`
	Spec    Spec   `yaml:"spec"`
}

type Spec struct {
	Port   int     `yaml:"port"`
	Agents []Agent `yaml:"agents"`
}

type Agent struct {
	Name           string   `yaml:"name"`
	AllowedDomains []string `yaml:"allowedDomains"`
}

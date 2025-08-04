package utils

import (
	"encoding/json"
	"os"
)

type Config struct {
	Server   string `json:"server"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	if err := json.Unmarshal(file, &config); err != nil {
		return nil, err
	}
	return &config, nil
}

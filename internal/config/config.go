package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
)

const cfgFileName = ".gatorconfig.json"

type Config struct {
	DbURL       string `json:"db_url"`
	CurrentUser string `json:"current_user_name"`
}

func (cfg *Config) SetUser(current_user_name string) error {
	cfg.CurrentUser = current_user_name
	return write(*cfg)
}

func Read() (Config, error) {
	cfgPath, err := getConfigLocation()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return Config{}, err
	}

	config := Config{}
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}

func write(cfg Config) error {
	data, err := json.Marshal(&cfg)
	if err != nil {
		return err
	}

	cfgPath, err := getConfigLocation()
	if err != nil {
		return err
	}

	var prettyJSON bytes.Buffer
	err = json.Indent(&prettyJSON, data, "", "  ") // Using two spaces for indentation
	if err != nil {
		return err
	}
	prettyJSON.WriteByte('\n')

	os.WriteFile(cfgPath, prettyJSON.Bytes(), 0664) // .rw-rw-r--
	return nil
}

func getConfigLocation() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(homeDir, cfgFileName)
	return fullPath, nil
}

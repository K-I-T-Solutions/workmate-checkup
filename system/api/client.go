package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const DefaultAPIURL = "https://api.workmate.kit-it-koblenz.de"

type Client struct {
	BaseURL string
	Token   string
}

type config struct {
	APIURL string `json:"api_url"`
	Token  string `json:"token"`
}

// NewClient loads auth from env var or ~/.workmate/config.json
func NewClient() (*Client, error) {
	token := os.Getenv("WORKMATE_API_TOKEN")
	apiURL := os.Getenv("WORKMATE_API_URL")

	if token == "" {
		cfg, err := loadConfig()
		if err != nil {
			return nil, fmt.Errorf("kein Token gefunden: setze WORKMATE_API_TOKEN oder konfiguriere ~/.workmate/config.json")
		}
		token = cfg.Token
		if apiURL == "" {
			apiURL = cfg.APIURL
		}
	}

	if apiURL == "" {
		apiURL = DefaultAPIURL
	}

	return &Client{
		BaseURL: apiURL,
		Token:   token,
	}, nil
}

func loadConfig() (config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return config{}, err
	}

	path := filepath.Join(home, ".workmate", "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return config{}, err
	}

	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, err
	}

	if cfg.Token == "" {
		return config{}, fmt.Errorf("token fehlt in config.json")
	}

	return cfg, nil
}

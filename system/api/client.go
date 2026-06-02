package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	DefaultAPIURL           = "https://api.workmate.kit-it-koblenz.de"
	DefaultKeycloakURL      = "https://login.kit-it-koblenz.de"
	DefaultKeycloakRealm    = "kit"
	DefaultKeycloakClientID = "workmate-checkup"
)

type Client struct {
	BaseURL string
	Token   string
}

type config struct {
	APIURL           string `json:"api_url"`
	Token            string `json:"token"`
	KeycloakURL      string `json:"keycloak_url,omitempty"`
	KeycloakRealm    string `json:"keycloak_realm,omitempty"`
	KeycloakClientID string `json:"keycloak_client_id,omitempty"`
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

// loadConfig reads the stored config file. Requires a token to be present.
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

// loadFullConfig lädt die gespeicherte Config, wendet ENV-Overrides an und füllt
// fehlende Felder mit Defaults. Wird von Login() genutzt — kein Token erforderlich.
func loadFullConfig() config {
	var cfg config

	// Gespeicherte Config einlesen (darf fehlen)
	if home, err := os.UserHomeDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(home, ".workmate", "config.json")); err == nil {
			json.Unmarshal(data, &cfg) //nolint:errcheck
		}
	}

	// ENV-Variablen überschreiben gespeicherte Werte
	if v := os.Getenv("WORKMATE_API_URL"); v != "" {
		cfg.APIURL = v
	}
	if v := os.Getenv("WORKMATE_KEYCLOAK_URL"); v != "" {
		cfg.KeycloakURL = v
	}
	if v := os.Getenv("WORKMATE_KEYCLOAK_REALM"); v != "" {
		cfg.KeycloakRealm = v
	}
	if v := os.Getenv("WORKMATE_KEYCLOAK_CLIENT_ID"); v != "" {
		cfg.KeycloakClientID = v
	}

	// Defaults für noch leere Felder
	if cfg.APIURL == "" {
		cfg.APIURL = DefaultAPIURL
	}
	if cfg.KeycloakURL == "" {
		cfg.KeycloakURL = DefaultKeycloakURL
	}
	if cfg.KeycloakRealm == "" {
		cfg.KeycloakRealm = DefaultKeycloakRealm
	}
	if cfg.KeycloakClientID == "" {
		cfg.KeycloakClientID = DefaultKeycloakClientID
	}

	return cfg
}

func saveConfig(cfg config) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, ".workmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0600)
}

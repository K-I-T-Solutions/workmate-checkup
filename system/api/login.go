package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type deviceAuthResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
	Error       string `json:"error"`
}

type oidcLoginRequest struct {
	IDToken     string `json:"id_token"`
	AccessToken string `json:"access_token,omitempty"`
}

// Login führt den OIDC Device Flow durch und speichert den WorkmateOS Token.
// Reihenfolge: gespeicherte Config → ENV-Variablen → Defaults.
func Login(apiURL string) error {
	cfg := loadFullConfig()
	if apiURL != "" {
		cfg.APIURL = apiURL
	}

	deviceEndpoint := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth/device", cfg.KeycloakURL, cfg.KeycloakRealm)
	tokenEndpoint := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", cfg.KeycloakURL, cfg.KeycloakRealm)

	// Schritt 1: Device Authorization anfordern
	devAuth, err := requestDeviceCode(deviceEndpoint, cfg.KeycloakClientID)
	if err != nil {
		return fmt.Errorf("device flow fehlgeschlagen: %w", err)
	}

	fmt.Println()
	fmt.Println("Bitte öffne folgende URL in deinem Browser und melde dich an:")
	fmt.Println()
	fmt.Printf("  %s\n", devAuth.VerificationURIComplete)
	fmt.Println()
	fmt.Printf("User Code: %s\n", devAuth.UserCode)
	fmt.Println()
	fmt.Println("Warte auf Authentifizierung...")

	// Schritt 2: Auf Token warten (polling)
	keycloakToken, err := pollForToken(devAuth, tokenEndpoint, cfg.KeycloakClientID)
	if err != nil {
		return fmt.Errorf("authentifizierung fehlgeschlagen: %w", err)
	}

	// Schritt 3: Keycloak Token gegen WorkmateOS JWT tauschen
	fmt.Println("Verifiziere Token mit WorkmateOS...")
	workMateToken, err := exchangeToken(cfg.APIURL, keycloakToken.IDToken, keycloakToken.AccessToken)
	if err != nil {
		return fmt.Errorf("token-austausch fehlgeschlagen: %w", err)
	}

	// Schritt 4: Vollständige Config speichern (inkl. Keycloak-Einstellungen)
	cfg.Token = workMateToken
	if err := saveConfig(cfg); err != nil {
		return fmt.Errorf("token konnte nicht gespeichert werden: %w", err)
	}

	fmt.Println("Login erfolgreich! Token gespeichert unter ~/.workmate/config.json")
	return nil
}

func requestDeviceCode(endpoint, clientID string) (deviceAuthResponse, error) {
	resp, err := http.PostForm(endpoint, url.Values{
		"client_id": {clientID},
		"scope":     {"openid email profile"},
	})
	if err != nil {
		return deviceAuthResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var devAuth deviceAuthResponse
	if err := json.Unmarshal(body, &devAuth); err != nil {
		return deviceAuthResponse{}, err
	}

	if devAuth.DeviceCode == "" {
		return deviceAuthResponse{}, fmt.Errorf("ungültige Antwort vom Keycloak-Server: %s", string(body))
	}

	return devAuth, nil
}

func pollForToken(devAuth deviceAuthResponse, tokenEndpoint, clientID string) (tokenResponse, error) {
	interval := time.Duration(devAuth.Interval) * time.Second
	if interval == 0 {
		interval = 5 * time.Second
	}
	deadline := time.Now().Add(time.Duration(devAuth.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(interval)

		resp, err := http.PostForm(tokenEndpoint, url.Values{
			"client_id":   {clientID},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {devAuth.DeviceCode},
			"scope":       {"openid email profile"},
		})
		if err != nil {
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var tok tokenResponse
		json.Unmarshal(body, &tok) //nolint:errcheck

		switch tok.Error {
		case "":
			if tok.AccessToken != "" {
				return tok, nil
			}
		case "authorization_pending":
			// weiterpollen
		case "slow_down":
			interval += 5 * time.Second
		default:
			return tokenResponse{}, fmt.Errorf("%s", tok.Error)
		}

		fmt.Print(".")
	}

	return tokenResponse{}, fmt.Errorf("timeout — bitte erneut versuchen")
}

func exchangeToken(apiURL, idToken, accessToken string) (string, error) {
	body, _ := json.Marshal(oidcLoginRequest{
		IDToken:     idToken,
		AccessToken: accessToken,
	})

	req, err := http.NewRequest("POST", apiURL+"/api/auth/oidc/login", strings.NewReader(string(body)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("API Fehler %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", err
	}

	token, ok := result["access_token"].(string)
	if !ok || token == "" {
		return "", fmt.Errorf("kein access_token in der Antwort")
	}

	return token, nil
}


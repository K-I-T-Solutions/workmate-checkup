package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	keycloakDeviceEndpoint = "https://login.kit-it-koblenz.de/realms/kit/protocol/openid-connect/auth/device"
	keycloakTokenEndpoint  = "https://login.kit-it-koblenz.de/realms/kit/protocol/openid-connect/token"
	keycloakClientID       = "workmate-checkup"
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

// Login führt den OIDC Device Flow durch und speichert den WorkmateOS Token
func Login(apiURL string) error {
	if apiURL == "" {
		apiURL = DefaultAPIURL
	}

	// Schritt 1: Device Authorization anfordern
	devAuth, err := requestDeviceCode()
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
	keycloakToken, err := pollForToken(devAuth)
	if err != nil {
		return fmt.Errorf("authentifizierung fehlgeschlagen: %w", err)
	}

	// Schritt 3: Keycloak Token gegen WorkmateOS JWT tauschen
	fmt.Println("Verifiziere Token mit WorkmateOS...")
	workMateToken, err := exchangeToken(apiURL, keycloakToken.IDToken, keycloakToken.AccessToken)
	if err != nil {
		return fmt.Errorf("token-austausch fehlgeschlagen: %w", err)
	}

	// Schritt 4: Token speichern
	if err := saveConfig(apiURL, workMateToken); err != nil {
		return fmt.Errorf("token konnte nicht gespeichert werden: %w", err)
	}

	fmt.Println("Login erfolgreich! Token gespeichert unter ~/.workmate/config.json")
	return nil
}

func requestDeviceCode() (deviceAuthResponse, error) {
	resp, err := http.PostForm(keycloakDeviceEndpoint, url.Values{
		"client_id": {keycloakClientID},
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

func pollForToken(devAuth deviceAuthResponse) (tokenResponse, error) {
	interval := time.Duration(devAuth.Interval) * time.Second
	if interval == 0 {
		interval = 5 * time.Second
	}
	deadline := time.Now().Add(time.Duration(devAuth.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(interval)

		resp, err := http.PostForm(keycloakTokenEndpoint, url.Values{
			"client_id":   {keycloakClientID},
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
		json.Unmarshal(body, &tok)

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

func saveConfig(apiURL, token string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(home, ".workmate")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	cfg := config{
		APIURL: apiURL,
		Token:  token,
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0600)
}

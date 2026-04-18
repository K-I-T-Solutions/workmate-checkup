package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type TicketRequest struct {
	Title         string `json:"title"`
	Description   string `json:"description,omitempty"`
	Priority      string `json:"priority,omitempty"`
	Category      string `json:"category,omitempty"`
	ReporterEmail string `json:"reporter_email,omitempty"`
}

type TicketResponse struct {
	ID       interface{} `json:"id"`
	Title    string      `json:"title"`
	Status   string      `json:"status"`
	Priority string      `json:"priority"`
}

func (c *Client) CreateTicket(req TicketRequest) (TicketResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return TicketResponse{}, err
	}

	httpReq, err := http.NewRequest("POST", c.BaseURL+"/api/v1/support/tickets", bytes.NewReader(body))
	if err != nil {
		return TicketResponse{}, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return TicketResponse{}, fmt.Errorf("API nicht erreichbar: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return TicketResponse{}, fmt.Errorf("API Fehler %d: %s", resp.StatusCode, string(respBody))
	}

	var ticket TicketResponse
	if err := json.Unmarshal(respBody, &ticket); err != nil {
		return TicketResponse{}, fmt.Errorf("ungültige API-Antwort: %w", err)
	}

	return ticket, nil
}

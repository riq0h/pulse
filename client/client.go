package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"pulse/config"
)

type Client struct {
	cfg        *config.Config
	httpClient *http.Client
}

type StatusRequest struct {
	Status     string `json:"status,omitempty"`
	Visibility string `json:"visibility,omitempty"`
	Language   string `json:"language,omitempty"`
}

type StatusResponse struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	Content   string `json:"content"`
	URL       string `json:"url"`
	URI       string `json:"uri"`
}

func New(cfg *config.Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{},
	}
}

func (c *Client) PostStatus(status string) (*StatusResponse, error) {
	apiURL := fmt.Sprintf("%s/api/v1/statuses", c.cfg.ServerURL)

	req := StatusRequest{
		Status:     status,
		Visibility: "public",
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.cfg.AccessToken)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("投稿に失敗しました: %s (status: %d)", string(body), resp.StatusCode)
	}

	var statusResp StatusResponse
	if err := json.Unmarshal(body, &statusResp); err != nil {
		return nil, err
	}

	return &statusResp, nil
}

func (c *Client) VerifyCredentials() error {
	apiURL := fmt.Sprintf("%s/api/v1/accounts/verify_credentials", c.cfg.ServerURL)

	httpReq, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.cfg.AccessToken)
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("認証情報の照合に失敗しました: %s (status: %d)", string(body), resp.StatusCode)
	}

	return nil
}

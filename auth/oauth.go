package auth

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"pulse/config"
)

const (
	redirectURI = "urn:ietf:wg:oauth:2.0:oob"
)

type AppRegistration struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Website      string `json:"website"`
	RedirectURI  string `json:"redirect_uri"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	VapidKey     string `json:"vapid_key"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	CreatedAt    int64  `json:"created_at"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

func RegisterApp(serverURL string) (*AppRegistration, error) {
	apiURL := fmt.Sprintf("%s/api/v1/apps", serverURL)

	data := map[string]string{
		"client_name":   "pulse",
		"redirect_uris": redirectURI,
		"scopes":        "read write",
		"website":       "https://github.com/pulse/pulse",
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("登録に失敗しました: %s (status: %d)", string(body), resp.StatusCode)
	}

	var app AppRegistration
	if err := json.NewDecoder(resp.Body).Decode(&app); err != nil {
		return nil, err
	}

	return &app, nil
}

func Authorize(cfg *config.Config) error {
	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "read write")

	authURL := fmt.Sprintf("%s/oauth/authorize?%s", cfg.ServerURL, params.Encode())

	fmt.Println("ブラウザ上でOAuth認証を開始します……")
	fmt.Println("認証URL:", authURL)

	if err := openBrowser(authURL); err != nil {
		fmt.Println("ブラウザの起動に失敗しました。手動でURLを入力してください。")
	}

	fmt.Print("\n認証コードを入力してください: ")

	reader := bufio.NewReader(os.Stdin)
	codeInput, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	// 前後の空白・改行・タブを全て削除
	code := strings.TrimSpace(codeInput)

	token, err := exchangeToken(cfg.ServerURL, cfg.ClientID, cfg.ClientSecret, code)
	if err != nil {
		return err
	}

	cfg.AccessToken = token.AccessToken
	return cfg.Save()
}

func exchangeToken(serverURL, clientID, clientSecret, code string) (*TokenResponse, error) {
	tokenURL := fmt.Sprintf("%s/oauth/token", serverURL)

	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", redirectURI)

	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("トークンに誤りがあります: %s (status: %d)", string(body), resp.StatusCode)
	}

	var token TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, err
	}

	return &token, nil
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("サポートされていないプラットフォームです")
	}

	return cmd.Start()
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"pulse/auth"
	"pulse/client"
	"pulse/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "未知のエラー: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("設定が読み込めませんでした: %w", err)
	}

	if len(os.Args) < 2 {
		if cfg.AccessToken == "" {
			return setupAccount(cfg)
		}
		fmt.Println("使用方法: pulse \"投稿文\"")
		fmt.Println("       pulse --setup")
		return nil
	}

	if os.Args[1] == "--setup" {
		return setupAccount(cfg)
	}

	if cfg.AccessToken == "" {
		fmt.Println("認証を開始します……")
		if err := setupAccount(cfg); err != nil {
			return err
		}
	}

	statusText := strings.Join(os.Args[1:], " ")
	if statusText == "" {
		return fmt.Errorf("投稿文が空です")
	}

	c := client.New(cfg)

	if err := c.VerifyCredentials(); err != nil {
		fmt.Println("認証処理に失敗しました。再試行します……")
		if err := setupAccount(cfg); err != nil {
			return err
		}
		c = client.New(cfg)
	}

	_, err = c.PostStatus(statusText)
	if err != nil {
		return fmt.Errorf("投稿に失敗しました: %w", err)
	}

	fmt.Println("✉️投稿成功")

	return nil
}

func setupAccount(cfg *config.Config) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== 処理開始 ===")

	if cfg.ServerURL == "" {
		fmt.Print("Enter your server URL (e.g., https://example.com): ")
		serverURL, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		cfg.ServerURL = strings.TrimSpace(serverURL)
	} else {
		fmt.Printf("接続中のサーバ: %s\n", cfg.ServerURL)
		fmt.Print("エンターキーを押下して確定するか、新しいサーバURLを入力してください: ")
		serverURL, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		serverURL = strings.TrimSpace(serverURL)
		if serverURL != "" {
			cfg.ServerURL = serverURL
			cfg.ClientID = ""
			cfg.ClientSecret = ""
			cfg.AccessToken = ""
		}
	}

	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		fmt.Println("\n登録中……")
		app, err := auth.RegisterApp(cfg.ServerURL)
		if err != nil {
			return fmt.Errorf("登録に失敗しました: %w", err)
		}

		cfg.ClientID = app.ClientID
		cfg.ClientSecret = app.ClientSecret

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("設定を保存できませんでした: %w", err)
		}

		fmt.Println("✓ 登録完了")
	}

	fmt.Println("\nOAuth認証処理開始")
	if err := auth.Authorize(cfg); err != nil {
		return fmt.Errorf("認証に失敗しました: %w", err)
	}

	fmt.Println("✓ 認証完了")

	return nil
}

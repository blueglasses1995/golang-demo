package main

import (
	"fmt"
	"time"
)

// サーバー設定
type ServerConfig struct {
	Host    string
	Port    int
	Timeout time.Duration
	MaxConn int
}

// オプション関数型
type ServerOption func(*ServerConfig)

// オプション関数群
func WithHost(host string) ServerOption {
	return func(c *ServerConfig) {
		c.Host = host
	}
}

func WithPort(port int) ServerOption {
	return func(c *ServerConfig) {
		c.Port = port
	}
}

func WithTimeout(timeout time.Duration) ServerOption {
	return func(c *ServerConfig) {
		c.Timeout = timeout
	}
}

func WithMaxConnections(max int) ServerOption {
	return func(c *ServerConfig) {
		c.MaxConn = max
	}
}

// サーバー作成関数
func NewServer(options ...ServerOption) *ServerConfig {
	// デフォルト設定
	config := &ServerConfig{
		Host:    "localhost",
		Port:    8080,
		Timeout: 30 * time.Second,
		MaxConn: 100,
	}

	// オプションを適用
	for _, option := range options {
		option(config)
	}

	return config
}

func main() {
	// デフォルト設定でサーバー作成
	server1 := NewServer()
	fmt.Printf("サーバー1: %+v\n", server1)

	// カスタム設定でサーバー作成
	server2 := NewServer(
		WithHost("0.0.0.0"),
		WithPort(9000),
		WithTimeout(60*time.Second),
	)
	fmt.Printf("サーバー2: %+v\n", server2)

	// 一部の設定のみ変更
	server3 := NewServer(
		WithPort(3000),
	)
	fmt.Printf("サーバー3: %+v\n", server3)
}

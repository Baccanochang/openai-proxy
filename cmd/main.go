package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"openai-proxy/internal/config"
	"openai-proxy/internal/proxy"
)

func main() {
	configPath := config.ResolveConfigPath()
	if customPath := os.Getenv("OPENAI_PROXY_CONFIG"); customPath != "" {
		configPath = customPath
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	http.HandleFunc("/v1/chat/completions", proxy.HandleChatCompletions(cfg))
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	proxy.SetLogLevel(cfg.LogLevel)

	log.Printf("openai-proxy listening on %s (log_level=%s)", cfg.ListenAddr, cfg.LogLevel)
	if err := http.ListenAndServe(cfg.ListenAddr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

package main

import (
	"github.com/stayfatal/Networking_Agent_Layer/internal/adapter/httpapi"
	"github.com/stayfatal/Networking_Agent_Layer/internal/adapter/ollama"
	"github.com/stayfatal/Networking_Agent_Layer/internal/adapter/transport"
	"github.com/stayfatal/Networking_Agent_Layer/internal/config"
	"github.com/stayfatal/Networking_Agent_Layer/internal/usecase"
	"log"
	"log/slog"
	"net/http"
)

func main() {
	cfg := config.Load()
	slog.Info("starting agent", "port", cfg.Port, "transport_url", cfg.TransportURL, "ollama_url", cfg.OllamaURL, "ollama_model", cfg.OllamaModel)
	service := usecase.New(ollama.New(cfg.OllamaURL, cfg.OllamaModel), transport.New(cfg.TransportURL))
	log.Fatal(http.ListenAndServe(":"+cfg.Port, httpapi.New(service)))
}

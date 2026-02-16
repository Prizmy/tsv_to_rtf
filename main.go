package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"biocad/internal/api"
	"biocad/internal/config"
	"biocad/internal/database"
	"biocad/internal/processor"
	"biocad/internal/repository"
	"biocad/internal/scanner"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	configPath := "config/config.yaml"
	if p := os.Getenv("CONFIG_PATH"); p != "" {
		configPath = p
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Ошибка загрузки конфига: %v", err)
	}

	log.Println("Конфигурация загружена успешно")

	pool, err := database.NewPool(ctx, &cfg.Database)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer pool.Close()

	log.Println("Подключение к БД установлено успешно")

	repo := repository.New(pool)
	if err := repo.Migrate(ctx); err != nil {
		log.Fatalf("Ошибка миграций: %v", err)
	}

	_ = os.MkdirAll(cfg.Directories.Input, 0755)
	_ = os.MkdirAll(cfg.Directories.Output, 0755)

	fileChan := make(chan string, 100)
	inputAbs, _ := filepath.Abs(cfg.Directories.Input)
	outputAbs, _ := filepath.Abs(cfg.Directories.Output)
	proc := processor.New(repo, outputAbs)

	go processor.RunPool(ctx, proc, fileChan, cfg.Workers)

	scn := scanner.New(inputAbs, cfg.ScanInterval, repo, fileChan)
	go scn.Run(ctx)

	apiHandler := api.NewHandler(repo)
	srv := api.NewServer(apiHandler, cfg.Server.Host, cfg.Server.Port)
	go func() {
		log.Printf("API слушает http://%s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Printf("API ошибка: %v", err)
		}
	}()

	log.Println("Сервис запущен. Сканирование:", cfg.Directories.Input)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Остановка сервиса...")
	cancel()

	if err := srv.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("Ошибка graceful shutdown API: %v", err)
	}
	fmt.Println("\nСервис остановлен")
}

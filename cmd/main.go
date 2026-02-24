package main

import (
    "log"
    "reindexer-service/internal/cache"
    "reindexer-service/internal/config"
    "reindexer-service/internal/handlers"
    "reindexer-service/internal/reindexer"
    "reindexer-service/internal/service"

    "github.com/gin-gonic/gin"
)

func main() {
    // Загрузка конфигурации
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Инициализация клиента Reindexer
    reindexerClient, err := reindexer.NewClient(cfg)
    if err != nil {
        log.Fatalf("Failed to create Reindexer client: %v", err)
    }
    defer reindexerClient.Close()

    // Проверка и создание коллекций
    if err := reindexerClient.InitCollections(); err != nil {
        log.Fatalf("Failed to initialize collections: %v", err)
    }

    // Инициализация кеша
    docCache := cache.NewDocumentCache(cfg.Cache.TTLMinutes)

    // Инициализация сервиса
    svc := service.NewService(reindexerClient, docCache)

    // Инициализация обработчиков
    handler := handlers.NewHandler(
        svc,
        cfg.Pagination.DefaultLimit,
        cfg.Pagination.MaxLimit,
    )

    // Настройка роутера
    router := gin.Default()
    
    // Health check
    router.GET("/health", handler.HealthCheck)
    
    // CRUD endpoints
    api := router.Group("/api/v1")
    {
        api.POST("/documents", handler.CreateDocument)
        api.GET("/documents", handler.ListDocuments)
        api.GET("/documents/:id", handler.GetDocument)
        api.PUT("/documents/:id", handler.UpdateDocument)
        api.DELETE("/documents/:id", handler.DeleteDocument)
    }

    // Запуск сервера
    serverAddr := cfg.Server.Host + ":" + cfg.Server.Port
    log.Printf("Server starting on %s", serverAddr)
    if err := router.Run(serverAddr); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}

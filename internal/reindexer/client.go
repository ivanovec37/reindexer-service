package reindexer

import (
    "fmt"
    "log"
    "strings"
    "reindexer-service/internal/config"
    "reindexer-service/internal/models"

    "github.com/restream/reindexer/v3"
    _ "github.com/restream/reindexer/v3/bindings/cproto"
)

type Client struct {
    DB       *reindexer.Reindexer
    Database string
}

func NewClient(cfg *config.Config) (*Client, error) {
    dsn := "cproto://127.0.0.1:6534/" + cfg.Reindexer.Database

    log.Printf("Connecting to Reindexer: %s", dsn)

    db := reindexer.NewReindex(dsn)
    if db == nil {
        return nil, fmt.Errorf("failed to create Reindexer client")
    }

    // Проверяем подключение
    status := db.Status()
    if status.Err != nil {
        return nil, fmt.Errorf("failed to connect: %w", status.Err)
    }

    log.Println("✅ Successfully connected to Reindexer")

    return &Client{
        DB:       db,
        Database: cfg.Reindexer.Database,
    }, nil
}

func (c *Client) InitCollections() error {
    // Проверяем статус
    status := c.DB.Status()
    if status.Err != nil {
        return fmt.Errorf("database not ready: %w", status.Err)
    }

    // Пытаемся создать коллекцию
    opts := reindexer.DefaultNamespaceOptions()
    err := c.DB.OpenNamespace(c.Database, opts, models.Document{})
    if err != nil {
        // Если коллекция уже существует - игнорируем
        if strings.Contains(err.Error(), "already exists") {
            log.Printf("Collection %s already exists", c.Database)
            return nil
        }
        // Если база не открыта - предупреждаем, но не фатально
        if strings.Contains(err.Error(), "not opened") {
            log.Printf("Database not opened, will be created on first write")
            return nil
        }
        return fmt.Errorf("failed to create namespace: %w", err)
    }

    log.Printf("Collection %s is ready", c.Database)
    return nil
}

// CreateDocument создаёт новый документ
func (c *Client) CreateDocument(doc *models.Document) error {
    _, err := c.DB.Insert(c.Database, doc)
    return err
}

// UpdateDocument обновляет документ
func (c *Client) UpdateDocument(doc *models.Document) error {
    _, err := c.DB.Update(c.Database, doc)
    return err
}

// GetDocument получает документ по ID
func (c *Client) GetDocument(id string) (*models.Document, error) {
    data, found := c.DB.Query(c.Database).Where("id", reindexer.EQ, id).Get()
    if !found {
        return nil, fmt.Errorf("document with id %s not found", id)
    }

    if doc, ok := data.(*models.Document); ok {
        return doc, nil
    }
    if doc, ok := data.(models.Document); ok {
        return &doc, nil
    }

    return nil, fmt.Errorf("failed to convert document")
}

// GetAllDocuments возвращает список документов с пагинацией
func (c *Client) GetAllDocuments(offset, limit int) ([]*models.Document, int, error) {
    var result []*models.Document

    // Подсчёт общего количества документов
    total := 0
    for {
        _, found := c.DB.Query(c.Database).Offset(total).Limit(1).Get()
        if !found {
            break
        }
        total++
        if total > 10000 {
            break
        }
    }

    // Получение документов с пагинацией
    for i := 0; i < limit; i++ {
        currentOffset := offset + i
        if currentOffset >= total {
            break
        }

        data, found := c.DB.Query(c.Database).Offset(currentOffset).Limit(1).Get()
        if !found {
            break
        }

        if doc, ok := data.(*models.Document); ok {
            result = append(result, doc)
        } else if doc, ok := data.(models.Document); ok {
            result = append(result, &doc)
        }
    }

    return result, total, nil
}

// DeleteDocument удаляет документ
func (c *Client) DeleteDocument(id string) error {
    count, err := c.DB.Query(c.Database).Where("id", reindexer.EQ, id).Delete()
    if err != nil {
        return fmt.Errorf("failed to delete: %w", err)
    }
    if count == 0 {
        return fmt.Errorf("document %s not found", id)
    }
    return nil
}

// Close закрывает соединение
func (c *Client) Close() {
    c.DB.Close()
}
package service

import (
    "reindexer-service/internal/cache"
    "reindexer-service/internal/models"
    "reindexer-service/internal/reindexer"
)

type Service struct {
    reindexerClient *reindexer.Client
    cache           *cache.DocumentCache
}

func NewService(reindexerClient *reindexer.Client, cache *cache.DocumentCache) *Service {
    return &Service{
        reindexerClient: reindexerClient,
        cache:           cache,
    }
}

// Document CRUD operations
func (s *Service) CreateDocument(doc *models.Document) error {
    return s.reindexerClient.CreateDocument(doc)
}

func (s *Service) GetDocument(id string) (*models.Document, error) {
    // Check cache first
    if cached, found := s.cache.Get(id); found {
        // Convert cached response back to Document
        return &models.Document{
            ID:          cached.ID,
            Title:       cached.Title,
            Description: cached.Description,
            CreatedAt:   cached.CreatedAt,
            UpdatedAt:   cached.UpdatedAt,
            Level1Items: convertLevel1Items(cached.Level1Items),
        }, nil
    }

    // Get from database
    doc, err := s.reindexerClient.GetDocument(id)
    if err != nil {
        return nil, err
    }

    // Cache the processed version
    s.cache.Set(id, doc.Process())
    return doc, nil
}

func (s *Service) UpdateDocument(doc *models.Document) error {
    // Invalidate cache
    s.cache.Delete(doc.ID)
    return s.reindexerClient.UpdateDocument(doc)
}

func (s *Service) DeleteDocument(id string) error {
    // Invalidate cache
    s.cache.Delete(id)
    return s.reindexerClient.DeleteDocument(id)
}

func (s *Service) GetAllDocuments(offset, limit int) ([]*models.Document, int, error) {
    return s.reindexerClient.GetAllDocuments(offset, limit)
}

// Helper function to convert Level1ItemResponse back to Level1Item
func convertLevel1Items(respItems []models.Level1ItemResponse) []models.Level1Item {
    items := make([]models.Level1Item, len(respItems))
    for i, item := range respItems {
        level2Items := make([]models.Level2Item, len(item.Level2Items))
        for j, l2 := range item.Level2Items {
            level2Items[j] = models.Level2Item{
                ID:    l2.ID,
                Name:  l2.Name,
                Value: l2.Value,
            }
        }
        items[i] = models.Level1Item{
            ID:          item.ID,
            Name:        item.Name,
            Sort:        item.Sort,
            Level2Items: level2Items,
        }
    }
    return items
}

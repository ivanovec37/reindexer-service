package handlers

import (
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    
    "reindexer-service/internal/models"
    "reindexer-service/internal/service"
)

type Handler struct {
    service      *service.Service
    defaultLimit int
    maxLimit     int
}

func NewHandler(service *service.Service, defaultLimit, maxLimit int) *Handler {
    return &Handler{
        service:      service,
        defaultLimit: defaultLimit,
        maxLimit:     maxLimit,
    }
}

// CreateDocument создает новый документ
func (h *Handler) CreateDocument(c *gin.Context) {
    var req models.DocumentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    doc := &models.Document{
        ID:          uuid.New().String(),
        Title:       req.Title,
        Description: req.Description,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
        Level1Items: req.Level1Items,
    }

    if err := h.service.CreateDocument(doc); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, doc.Process())
}

// GetDocument получает документ по ID (с кешированием)
func (h *Handler) GetDocument(c *gin.Context) {
    id := c.Param("id")

    doc, err := h.service.GetDocument(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
        return
    }

    c.JSON(http.StatusOK, doc.Process())
}

// ListDocuments возвращает список документов с пагинацией
func (h *Handler) ListDocuments(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(h.defaultLimit)))
    
    if page < 1 {
        page = 1
    }
    if limit < 1 {
        limit = h.defaultLimit
    }
    if limit > h.maxLimit {
        limit = h.maxLimit
    }
    
    offset := (page - 1) * limit
    
    docs, total, err := h.service.GetAllDocuments(offset, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "data":       docs,
        "total":      total,
        "page":       page,
        "limit":      limit,
        "totalPages": (total + limit - 1) / limit,
    })
}

// UpdateDocument обновляет документ
func (h *Handler) UpdateDocument(c *gin.Context) {
    id := c.Param("id")
    
    var req models.DocumentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    doc := &models.Document{
        ID:          id,
        Title:       req.Title,
        Description: req.Description,
        UpdatedAt:   time.Now(),
        Level1Items: req.Level1Items,
    }
    
    if err := h.service.UpdateDocument(doc); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, doc.Process())
}

// DeleteDocument удаляет документ
func (h *Handler) DeleteDocument(c *gin.Context) {
    id := c.Param("id")
    
    if err := h.service.DeleteDocument(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Document deleted successfully"})
}

// HealthCheck проверка здоровья сервиса
func (h *Handler) HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "time":   time.Now(),
    })
}
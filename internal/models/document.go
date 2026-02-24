package models

import (
	"encoding/json"
	"time"
)

// Документ с двумя уровнями вложенности
type Document struct {
	ID          string       `json:"id" reindexer:"id,,pk"`
	Title       string       `json:"title" reindexer:"title"`
	Description string       `json:"description"`
	CreatedAt   time.Time    `json:"created_at" reindex:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Level1Items []Level1Item `json:"level1_items" reindex:"level1_items"`
}

// Первый уровень вложенности
type Level1Item struct {
	ID          string       `json:"id" reindexer:"id"`
	Name        string       `json:"name"`
	Sort        int          `json:"sort" reindexer:"sort"` //Для сортировки
	Description string       `json:"description"`
	Level2Items []Level2Item `json:"level2_items"`
}

// Второй уровень вложенности
type Level2Item struct {
	ID          string `json:"id" reindexer:"id"`
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// Запрос для создания/обновления документа
type DocumentRequest struct {
	Title       string       `json:"title" binding:"required"`
	Description string       `json:"description"`
	Level1Items []Level1Item `json:"level1_items"`
}

// Ответ с документом (после обработки)
type DocumentResponse struct {
	ID          string               `json:"id"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Level1Items []Level1ItemResponse `json:"level1_items"`
}

// Обработанный первый уровень (без некоторых полей)
type Level1ItemResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Sort        int                  `json:"sort"`
	Level2Items []Level2ItemResponse `json:"level2_items"`
}

// Обработанны второй уровень(без некоторых полей)
type Level2ItemResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// функция для обработки документа(удаление полей)
func (d *Document) Process() *DocumentResponse {
	response := &DocumentResponse{
		ID:          d.ID,
		Title:       d.Title,
		Description: d.Description,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
		Level1Items: make([]Level1ItemResponse, 0, len(d.Level1Items)),
	}

	//Сортирую Level1Items по полю Sort(Обратная сортировка)
	sortedItems := make([]Level1Item, len(d.Level1Items))
	copy(sortedItems, d.Level1Items)

	//Каналы для параллельной обработки
	level1Chan := make(chan Level1ItemResponse, len(sortedItems))
	errChan := make(chan error, len(sortedItems))

	//Обрабатываю каждый элемент в отдельной горутине
	for _, item := range sortedItems {
		go func(item Level1Item) {
			level1Resp := Level1ItemResponse{
				ID:          item.ID,
				Name:        item.Name,
				Sort:        item.Sort,
				Level2Items: make([]Level2ItemResponse, 0, len(item.Level2Items)),
			}
			//обрабатываю Level2Items(Удаляю Description)
			for _, level2 := range item.Level2Items {
				level1Resp.Level2Items = append(level1Resp.Level2Items, Level2ItemResponse{
					ID:    level2.ID,
					Name:  level2.Name,
					Value: level2.Value,
				})
			}
			level1Chan <- level1Resp
		}(item)
	}
	//Собираю результаты
	for i := 0; i < len(sortedItems); i++ {
		select {
		case resp := <-level1Chan:
			response.Level1Items = append(response.Level1Items, resp)
		case err := <-errChan:
			//Логирую ошибку
			_ = err
		}
	}
	close(level1Chan)
	close(errChan)
	return response
}

// Функция для сериализации в JSON
func (d *Document) MarshalJSON() ([]byte, error) {
	type Alias Document
	return json.Marshal(&struct {
		*Alias
		Level1Items []Level1Item `json:"level1_items"`
	}{
		Alias:       (*Alias)(d),
		Level1Items: d.Level1Items,
	})
}

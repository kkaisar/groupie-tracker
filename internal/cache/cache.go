// Package cache хранит результат FetchArtists в памяти с TTL.
// Внешний API медленный и редко меняется — нет смысла дёргать его
// на каждый HTTP-запрос пользователя.
package cache

import (
	"context"
	"sync"
	"time"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/models"
)

// Artists — кэш списка артистов.
//
// Безопасен для конкурентного использования: данные защищены RWMutex.
// Если несколько горутин одновременно "промахиваются", только одна
// делает реальный запрос к API — остальные ждут.
type Artists struct {
	mu      sync.RWMutex
	data    []models.Artist
	expires time.Time
	ttl     time.Duration
}

// NewArtists создаёт пустой кэш с указанным TTL (например, 5 минут).
func NewArtists(ttl time.Duration) *Artists {
	return &Artists{ttl: ttl}
}

// Get возвращает закэшированный список или, если TTL истёк,
// дёргает API и обновляет кэш.
//
// Использует RWMutex: чтение защищается RLock'ом (много читателей
// одновременно), запись — Lock'ом (эксклюзивно).
func (c *Artists) Get(ctx context.Context) ([]models.Artist, error) {
	// Быстрая ветка: читаем под RLock.
	c.mu.RLock()
	if time.Now().Before(c.expires) && c.data != nil {
		d := c.data
		c.mu.RUnlock()
		return d, nil
	}
	c.mu.RUnlock()

	// Медленная ветка: TTL истёк или кэш пуст. Берём эксклюзивный Lock.
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check: пока мы ждали Lock, могла быть параллельная горутина,
	// которая уже всё обновила. Проверяем ещё раз — чтобы не делать
	// лишний запрос к API.
	if time.Now().Before(c.expires) && c.data != nil {
		return c.data, nil
	}

	fresh, err := api.FetchArtists(ctx)
	if err != nil {
		return nil, err
	}
	c.data = fresh
	c.expires = time.Now().Add(c.ttl)
	return fresh, nil
}

// ByID находит артиста по id в кэше. Если кэш пуст — наполнит.
// Возвращает api.ErrNotFound, если артиста с таким id нет.
func (c *Artists) ByID(ctx context.Context, id int) (models.Artist, error) {
	list, err := c.Get(ctx)
	if err != nil {
		return models.Artist{}, err
	}
	for _, a := range list {
		if a.ID == id {
			return a, nil
		}
	}
	return models.Artist{}, api.ErrNotFound
}

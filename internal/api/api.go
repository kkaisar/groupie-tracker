// Package api отвечает за общение с внешним API groupietrackers.
// Здесь и только здесь живут HTTP-запросы и JSON-парсинг.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"groupie-tracker/internal/models"
)

const baseURL = "https://groupietrackers.herokuapp.com/api"

// ErrNotFound — sentinel error: возвращается, когда API ответил 404.
var ErrNotFound = errors.New("api: not found")

// client — общий http.Client с таймаутом.
// Дефолтный http.DefaultClient таймаута не имеет, и зависший внешний сервер
// может намертво держать наши соединения. Свой клиент с Timeout — защита.
var client = &http.Client{
	Timeout: 10 * time.Second,
}

// doGET — внутренний хелпер: создаёт GET с контекстом, проверяет статус,
// декодирует JSON в out. Сократил повторы в Fetch*-функциях.
//
// Параметр out — это указатель на структуру/срез, куда декодируется ответ
// (тот же подход, что у json.Unmarshal).
//
// notFoundIs404 — если true и сервер ответил 404, возвращаем ErrNotFound.
// Для FetchArtists (где url — это коллекция) 404 — это уже настоящая ошибка.
func doGET(ctx context.Context, url string, out any, notFoundIs404 bool) error {
	// NewRequestWithContext — запрос, привязанный к контексту.
	// Если ctx отменён (например, клиент закрыл вкладку) — запрос прервётся.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("api: new request %s: %w", url, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("api: get %s: %w", url, err)
	}
	defer resp.Body.Close()

	if notFoundIs404 && resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("api: %s returned %s", url, resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("api: decode %s: %w", url, err)
	}
	return nil
}

// FetchArtists скачивает /artists и возвращает срез артистов.
func FetchArtists(ctx context.Context) ([]models.Artist, error) {
	var artists []models.Artist
	if err := doGET(ctx, baseURL+"/artists", &artists, false); err != nil {
		return nil, err
	}
	return artists, nil
}

// FetchArtist скачивает одного артиста по id с эндпоинта /artists/{id}.
func FetchArtist(ctx context.Context, id int) (models.Artist, error) {
	url := baseURL + "/artists/" + strconv.Itoa(id)
	var artist models.Artist
	if err := doGET(ctx, url, &artist, true); err != nil {
		return models.Artist{}, err
	}
	return artist, nil
}

// FetchLocation скачивает /locations/{id}.
func FetchLocation(ctx context.Context, url string) (models.Location, error) {
	var loc models.Location
	if err := doGET(ctx, url, &loc, true); err != nil {
		return models.Location{}, err
	}
	return loc, nil
}

// FetchDate скачивает /dates/{id}.
func FetchDate(ctx context.Context, url string) (models.Date, error) {
	var date models.Date
	if err := doGET(ctx, url, &date, true); err != nil {
		return models.Date{}, err
	}
	return date, nil
}

// FetchRelation скачивает /relation/{id}.
func FetchRelation(ctx context.Context, url string) (models.Relation, error) {
	var rel models.Relation
	if err := doGET(ctx, url, &rel, true); err != nil {
		return models.Relation{}, err
	}
	return rel, nil
}

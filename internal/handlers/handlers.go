// Package handlers содержит HTTP-обработчики веб-сайта.
package handlers

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/models"
)

// ArtistsSource — то, что нужно хендлерам от слоя данных.
// Этот интерфейс объявлен в пакете-потребителе (handlers), а не в пакете-провайдере
// (cache) — это идиома Go: "interfaces accept what they need, not what's given".
// Удобство: в тестах подменяем на mock, в проде — на *cache.Artists.
type ArtistsSource interface {
	Get(ctx context.Context) ([]models.Artist, error)
	ByID(ctx context.Context, id int) (models.Artist, error)
}

// Handler группирует зависимости, нужные всем хендлерам.
type Handler struct {
	Templates *template.Template
	Artists   ArtistsSource
}

// New создаёт Handler с готовыми зависимостями.
func New(templates *template.Template, artists ArtistsSource) *Handler {
	return &Handler{Templates: templates, Artists: artists}
}

// ---------- Ошибки ----------

type errorPageData struct {
	Status  int
	Title   string
	Message string
}

func (h *Handler) renderError(w http.ResponseWriter, status int, title, message string) {
	w.WriteHeader(status)
	data := errorPageData{Status: status, Title: title, Message: message}
	if err := h.Templates.ExecuteTemplate(w, "error.html", data); err != nil {
		log.Printf("renderError: %v", err)
	}
}

func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.renderError(w, http.StatusNotFound,
		"Страница не найдена",
		"Возможно, ссылка устарела или была введена с ошибкой.")
}

func (h *Handler) ServerError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("server error on %s: %v", r.URL.Path, err)
	h.renderError(w, http.StatusInternalServerError,
		"Внутренняя ошибка",
		"Что-то пошло не так. Попробуйте обновить страницу позже.")
}

// ---------- Главная ----------

type homePageData struct {
	Query    string
	YearFrom string
	YearTo   string
	Artists  []models.Artist
}

// Home — главная: список (отфильтрованных) артистов.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	// r.Context() отменится, если клиент закрыл вкладку — и API-запрос прервётся.
	artists, err := h.Artists.Get(r.Context())
	if err != nil {
		h.ServerError(w, r, err)
		return
	}

	q := r.URL.Query()
	data := homePageData{
		Query:    q.Get("q"),
		YearFrom: q.Get("year_from"),
		YearTo:   q.Get("year_to"),
		Artists:  filterArtists(artists, q.Get("q"), q.Get("year_from"), q.Get("year_to")),
	}

	if err := h.Templates.ExecuteTemplate(w, "home.html", data); err != nil {
		log.Printf("home: render: %v", err)
	}
}

func filterArtists(artists []models.Artist, query, yearFromStr, yearToStr string) []models.Artist {
	q := strings.ToLower(strings.TrimSpace(query))
	yearFrom, _ := strconv.Atoi(yearFromStr)
	yearTo, _ := strconv.Atoi(yearToStr)

	var result []models.Artist
	for _, a := range artists {
		if q != "" && !strings.Contains(strings.ToLower(a.Name), q) {
			continue
		}
		if yearFrom > 0 && a.CreationDate < yearFrom {
			continue
		}
		if yearTo > 0 && a.CreationDate > yearTo {
			continue
		}
		result = append(result, a)
	}
	return result
}

// ---------- Страница артиста ----------

type artistPageData struct {
	Artist   models.Artist
	Location models.Location
	Date     models.Date
	Relation models.Relation
}

// Artist — обработчик /artist/{id}.
// Сам артист берётся из кэша, а Location/Date/Relation качаются параллельно.
func (h *Handler) Artist(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.NotFound(w, r)
		return
	}

	artist, err := h.Artists.ByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			h.NotFound(w, r)
			return
		}
		h.ServerError(w, r, err)
		return
	}

	// Параллельно тянем три ресурса. Все три не зависят друг от друга,
	// поэтому ждать их последовательно — терять секунды на ровном месте.
	location, date, relation := fetchArtistDetails(r.Context(), artist)

	data := artistPageData{
		Artist:   artist,
		Location: location,
		Date:     date,
		Relation: relation,
	}
	if err := h.Templates.ExecuteTemplate(w, "artist.html", data); err != nil {
		log.Printf("artist %d: render: %v", id, err)
	}
}

// fetchArtistDetails качает Location, Date и Relation одновременно.
// Если что-то одно упало — возвращает нулевое значение для упавшего
// (graceful degradation: страница рендерится с тем, что есть).
//
// sync.WaitGroup ждёт, пока все запущенные горутины не позовут Done().
// Это самый простой способ "запустить N задач и дождаться всех".
func fetchArtistDetails(ctx context.Context, a models.Artist) (models.Location, models.Date, models.Relation) {
	var (
		wg       sync.WaitGroup
		location models.Location
		date     models.Date
		relation models.Relation
	)

	wg.Add(3) // объявляем, что ждём 3 завершения

	go func() {
		defer wg.Done() // отметим завершение при выходе из горутины
		loc, err := api.FetchLocation(ctx, a.Locations)
		if err != nil {
			log.Printf("artist %d: location: %v", a.ID, err)
			return
		}
		location = loc
	}()

	go func() {
		defer wg.Done()
		d, err := api.FetchDate(ctx, a.ConcertDates)
		if err != nil {
			log.Printf("artist %d: date: %v", a.ID, err)
			return
		}
		date = d
	}()

	go func() {
		defer wg.Done()
		rel, err := api.FetchRelation(ctx, a.Relations)
		if err != nil {
			log.Printf("artist %d: relation: %v", a.ID, err)
			return
		}
		relation = rel
	}()

	wg.Wait() // блокируемся, пока все 3 не вызовут Done

	return location, date, relation
}

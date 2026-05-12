package handlers

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"groupie-tracker/internal/api"
	"groupie-tracker/internal/models"
)

// ---------- TestFilterArtists ----------

func TestFilterArtists(t *testing.T) {
	artists := []models.Artist{
		{ID: 1, Name: "Queen", CreationDate: 1970},
		{ID: 2, Name: "The Beatles", CreationDate: 1960},
		{ID: 3, Name: "Pink Floyd", CreationDate: 1965},
		{ID: 4, Name: "Led Zeppelin", CreationDate: 1968},
	}

	tests := []struct {
		name     string
		query    string
		yearFrom string
		yearTo   string
		wantIDs  []int
	}{
		{name: "no filter", wantIDs: []int{1, 2, 3, 4}},
		{name: "name exact", query: "Queen", wantIDs: []int{1}},
		{name: "name partial", query: "the", wantIDs: []int{2}},
		{name: "name case-insensitive", query: "QUEEN", wantIDs: []int{1}},
		{name: "name trim spaces", query: "  queen  ", wantIDs: []int{1}},
		{name: "year from", yearFrom: "1965", wantIDs: []int{1, 3, 4}},
		{name: "year to", yearTo: "1965", wantIDs: []int{2, 3}},
		{name: "combo name + range", query: "led", yearFrom: "1965", yearTo: "1975", wantIDs: []int{4}},
		{name: "no match", query: "nirvana", wantIDs: nil},
		{name: "invalid year ignored", yearFrom: "abc", wantIDs: []int{1, 2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterArtists(artists, tt.query, tt.yearFrom, tt.yearTo)
			gotIDs := extractIDs(got)
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Errorf("got IDs %v, want %v", gotIDs, tt.wantIDs)
			}
		})
	}
}

func extractIDs(artists []models.Artist) []int {
	if len(artists) == 0 {
		return nil
	}
	ids := make([]int, len(artists))
	for i, a := range artists {
		ids[i] = a.ID
	}
	return ids
}

// ---------- TestHome ----------

// mockArtistsSource — test double, реализует ArtistsSource без сети.
// Так как Go проверяет реализацию интерфейсов структурно (duck typing),
// достаточно иметь нужные методы с правильными сигнатурами.
type mockArtistsSource struct {
	artists []models.Artist
	err     error
}

func (m *mockArtistsSource) Get(ctx context.Context) ([]models.Artist, error) {
	return m.artists, m.err
}

func (m *mockArtistsSource) ByID(ctx context.Context, id int) (models.Artist, error) {
	for _, a := range m.artists {
		if a.ID == id {
			return a, nil
		}
	}
	return models.Artist{}, api.ErrNotFound
}

// TestHome проверяет хендлер Home через httptest.
// httptest.NewRecorder — фейковый ResponseWriter, который сохраняет
// статус и тело в памяти. Реального сервера не поднимаем.
func TestHome(t *testing.T) {
	// Парсим реальные шаблоны: путь относительно директории теста.
	// internal/handlers/ → ../../templates/
	tmpl, err := template.ParseGlob("../../templates/*.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}

	h := &Handler{
		Templates: tmpl,
		Artists: &mockArtistsSource{
			artists: []models.Artist{
				{ID: 1, Name: "Queen", Image: "url1", CreationDate: 1970},
				{ID: 2, Name: "The Beatles", Image: "url2", CreationDate: 1960},
			},
		},
	}

	tests := []struct {
		name        string
		url         string
		wantStatus  int
		wantInBody  []string // подстроки, которые должны присутствовать
		notInBody   []string // подстроки, которых быть НЕ должно
	}{
		{
			name:       "без фильтра — все артисты",
			url:        "/",
			wantStatus: http.StatusOK,
			wantInBody: []string{"Queen", "The Beatles"},
		},
		{
			name:       "поиск находит одного",
			url:        "/?q=queen",
			wantStatus: http.StatusOK,
			wantInBody: []string{"Queen"},
			notInBody:  []string{"The Beatles"},
		},
		{
			name:       "фильтр по году — отсекает старые",
			url:        "/?year_from=1965",
			wantStatus: http.StatusOK,
			wantInBody: []string{"Queen"},
			notInBody:  []string{"The Beatles"},
		},
		{
			name:       "пустой результат — сообщение",
			url:        "/?q=xxx",
			wantStatus: http.StatusOK,
			wantInBody: []string{"Ничего не найдено"},
		},
		{
			name:       "форма помнит ввод",
			url:        "/?q=queen&year_from=1970",
			wantStatus: http.StatusOK,
			wantInBody: []string{`value="queen"`, `value="1970"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			w := httptest.NewRecorder()

			h.Home(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status: got %d, want %d", w.Code, tt.wantStatus)
			}

			body := w.Body.String()
			for _, want := range tt.wantInBody {
				if !strings.Contains(body, want) {
					t.Errorf("body should contain %q", want)
				}
			}
			for _, notWant := range tt.notInBody {
				if strings.Contains(body, notWant) {
					t.Errorf("body should NOT contain %q", notWant)
				}
			}
		})
	}
}

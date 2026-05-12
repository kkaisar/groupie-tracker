// Точка входа в приложение. Здесь только сборка и запуск.
package main

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"groupie-tracker/internal/cache"
	"groupie-tracker/internal/handlers"
)

func main() {
	// 1. Шаблоны — парсим один раз при старте.
	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	// 2. Кэш артистов с TTL 5 минут.
	artistsCache := cache.NewArtists(5 * time.Minute)

	// 3. Хендлер с зависимостями.
	h := handlers.New(tmpl, artistsCache)

	// 4. Mux.
	mux := http.NewServeMux()

	// Статика.
	mux.Handle("GET /static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	// Страницы.
	mux.HandleFunc("GET /{$}", h.Home)
	mux.HandleFunc("GET /artist/{id}", h.Artist)

	// Catch-all 404 для всего остального.
	mux.HandleFunc("GET /", h.NotFound)

	// 5. Сервер с таймаутами — защита от медленных клиентов.
	addr := ":8080"
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("server starting on http://localhost%s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

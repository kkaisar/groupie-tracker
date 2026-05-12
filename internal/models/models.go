// Package models описывает структуры данных, в которые мы парсим
// JSON-ответы внешнего API groupietrackers.herokuapp.com.
package models

// Artist — один артист/группа из эндпоинта /artists.
// /artists возвращает сразу массив таких объектов: [Artist, Artist, ...].
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`    // URL на /locations/{id}
	ConcertDates string   `json:"concertDates"` // URL на /dates/{id}
	Relations    string   `json:"relations"`    // URL на /relation/{id}
}

// Location — один элемент массива из /locations → index.
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"` // URL на /dates/{id}
}

// Date — один элемент массива из /dates → index.
type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

// Relation — один элемент массива из /relation → index.
// datesLocations — объект с произвольными ключами-локациями,
// поэтому в Go это map, а не struct.
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// LocationsResponse оборачивает ответ /locations: { "index": [...] }.
// Эндпоинты locations/dates/relation отдают не голый массив, а объект
// с одним полем "index" — поэтому нам нужен отдельный тип-обёртка.
type LocationsResponse struct {
	Index []Location `json:"index"`
}

// DatesResponse оборачивает ответ /dates.
type DatesResponse struct {
	Index []Date `json:"index"`
}

// RelationsResponse оборачивает ответ /relation.
type RelationsResponse struct {
	Index []Relation `json:"index"`
}

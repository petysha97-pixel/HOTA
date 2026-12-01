package service

import (
	"HOTA/internal/models"
	"errors"
	"net/http"
	"strconv"
)

// ParseSearchPage проверяет limit и offset до обращения к БД.
func ParseSearchPage(r *http.Request) (models.SearchPage, error) {
	p := models.SearchPage{Limit: 30}
	for _, name := range []string{"limit", "offset"} {
		values, exists := r.URL.Query()[name]
		if !exists {
			continue
		}
		if len(values) != 1 {
			return p, errors.New("limit и offset указываются один раз")
		}
		v, err := strconv.Atoi(values[0])
		if err != nil || (name == "limit" && (v < 1 || v > 100)) || (name == "offset" && (v < 0 || v > 10000)) {
			return p, errors.New("limit: 1–100, offset: 0–10000")
		}
		if name == "limit" {
			p.Limit = v
		} else {
			p.Offset = v
		}
	}
	return p, nil
}

// SearchPageHeaders сохраняет прежний JSON-массив и сообщает фронту, есть ли следующая страница.
func SearchPageHeaders(w http.ResponseWriter, p models.SearchPage, more bool) {
	limit, offset := p.Bounds()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Pagination-Limit", strconv.Itoa(limit))
	w.Header().Set("X-Pagination-Offset", strconv.Itoa(offset))
	w.Header().Set("X-Pagination-Has-More", strconv.FormatBool(more && offset+limit <= 10000))
	if more && offset+limit <= 10000 {
		w.Header().Set("X-Pagination-Next-Offset", strconv.Itoa(offset+limit))
	}
}

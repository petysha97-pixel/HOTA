package models

// SearchPage ограничивает число карточек, которые загружаются из БД за один запрос.
type SearchPage struct {
	Limit  int
	Offset int
}

// Bounds задаёт безопасные значения и для внутренних вызовов репозитория.
func (p SearchPage) Bounds() (int, int) {
	limit := p.Limit
	if limit < 1 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	if offset > 10000 {
		offset = 10000
	}
	return limit, offset
}

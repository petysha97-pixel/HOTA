package models

// Счётчики для карточки проекта и состояние реакции текущего пользователя.
type ProjectActivity struct {
	Comments  int  `json:"comments"`
	Reactions int  `json:"reactions"`
	Reacted   bool `json:"reacted"`
}
type ProjectComment struct {
	ID        int64  `json:"id"`
	UserID    *int   `json:"userID"`
	Nickname  string `json:"nickname"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
	CanDelete bool   `json:"canDelete"`
}
type ProjectCommentsPage struct {
	Comments   []ProjectComment `json:"comments"`
	HasMore    bool             `json:"hasMore"`
	NextBefore int64            `json:"nextBefore"`
}

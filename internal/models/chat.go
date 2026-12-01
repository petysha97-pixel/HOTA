package models

// Автор содержит только публичные данные. DisplayName — @никнейм, без ФИО.
type ChatAuthor struct {
	UserID      int              `json:"userID"`
	DisplayName string           `json:"displayName"`
	Role        string           `json:"role"`
	Stack       []ChatTechnology `json:"stack"`
	Deleted     bool             `json:"deleted"`
}
type ChatTechnology struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreatedAt — полная дата и время в UTC, например 2026-11-15T12:30:45.123Z.
type ChatMessage struct {
	ID        int64      `json:"id"`
	ChatType  string     `json:"chatType"`
	ChatID    int        `json:"chatID"`
	UserID    int        `json:"userID"`
	Text      string     `json:"text"`
	ClientID  string     `json:"clientID"`
	CreatedAt string     `json:"createdAt"`
	Author    ChatAuthor `json:"author"`
}
type ChatPage struct {
	Messages   []ChatMessage `json:"messages"`
	HasMore    bool          `json:"hasMore"`
	NextAfter  int64         `json:"nextAfter"`
	NextBefore int64         `json:"nextBefore"`
	ReadOnly   bool          `json:"readOnly"`
}
type DirectChat struct {
	UserID int        `json:"userID"`
	Peer   ChatAuthor `json:"peer"`
	Last   string     `json:"last"`
	LastAt string     `json:"lastAt"`
	LastID int64      `json:"lastID"`
	Unread int        `json:"unread"`
}
type ProjectChat struct {
	ProjectID   int    `json:"projectID"`
	ProjectName string `json:"projectName"`
	Last        string `json:"last"`
	LastAt      string `json:"lastAt"`
	LastID      int64  `json:"lastID"`
	Unread      int    `json:"unread"`
	ReadOnly    bool   `json:"readOnly"`
}
type ChatUnread struct {
	Direct  int `json:"direct"`
	Project int `json:"project"`
	Total   int `json:"total"`
}

package chat

import (
	repo "HOTA/internal/repositories/chat"
	"HOTA/internal/service"
	"net/http"
)

// Показываем только проектные чаты, к которым у пользователя есть доступ.
func (h *Handler) ProjectList(w http.ResponseWriter, r *http.Request) {
	me, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", 401)
		return
	}
	limit, offset, err := listQuery(r)
	if err != nil {
		fail(w, err)
		return
	}
	chats, more, err := repo.ListProjects(me, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, map[string]any{"chats": chats, "hasMore": more, "nextOffset": offset + len(chats)})
}

// Загружаем историю проекта с обязательной проверкой текущего участия.
func (h *Handler) ProjectHistory(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "id")
	if !ok {
		return
	}
	q, err := pageQuery(r)
	if err != nil {
		fail(w, err)
		return
	}
	page, err := repo.ProjectHistory(me, id, q)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, page)
}

// Сохраняем проектное сообщение и рассылаем его через тот же hub, что и WebSocket.
func (h *Handler) ProjectSend(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "id")
	if !ok {
		return
	}
	var body sendInput
	if !decodeBody(w, r, &body) {
		return
	}
	if err := validateMessage(body.Text, body.ClientID); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	m, duplicate, err := h.send(me, id, "project", body.Text, body.ClientID, nil)
	if err != nil {
		fail(w, err)
		return
	}
	status := 201
	if duplicate {
		status = 200
	}
	jsonReply(w, status, map[string]any{"message": m, "duplicate": duplicate})
}

// Отмечаем прочтение проекта, не меняя отметки других участников.
func (h *Handler) ProjectRead(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "id")
	if !ok {
		return
	}
	var body readInput
	if !decodeBody(w, r, &body) {
		return
	}
	if body.LastID == nil {
		http.Error(w, "Передайте lastID", 400)
		return
	}
	if err := h.markRead(me, id, "project", *body.LastID, nil); err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, map[string]bool{"read": true})
}

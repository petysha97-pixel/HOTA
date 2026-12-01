package chat

import (
	repo "HOTA/internal/repositories/chat"
	"HOTA/internal/service"
	"net/http"
)

// Показываем страницу личных переписок текущего пользователя.
func (h *Handler) DirectList(w http.ResponseWriter, r *http.Request) {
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
	chats, more, err := repo.ListDirect(me, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, map[string]any{"chats": chats, "hasMore": more, "nextOffset": offset + len(chats)})
}

// DirectPeer отдаёт имя, роль и технологии для шапки чата без полного профиля.
func (h *Handler) DirectPeer(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "userID")
	if !ok {
		return
	}
	peer, err := repo.DirectPeer(me, id)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, peer)
}

// Загружаем ограниченную страницу истории с указанным собеседником.
func (h *Handler) DirectHistory(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "userID")
	if !ok {
		return
	}
	q, err := pageQuery(r)
	if err != nil {
		fail(w, err)
		return
	}
	page, err := repo.DirectHistory(me, id, q)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, page)
}

// HTTP-отправка использует те же права, квоту и рассылку, что и WebSocket.
func (h *Handler) DirectSend(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "userID")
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
	m, duplicate, err := h.send(me, id, "direct", body.Text, body.ClientID, nil)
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

// Запоминаем последнее прочитанное сообщение только для текущего пользователя.
func (h *Handler) DirectRead(w http.ResponseWriter, r *http.Request) {
	me, id, ok := identity(w, r, "userID")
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
	if err := h.markRead(me, id, "direct", *body.LastID, nil); err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, map[string]bool{"read": true})
}

// Возвращаем отдельные и общий счётчики непрочитанных сообщений.
func (h *Handler) Unread(w http.ResponseWriter, r *http.Request) {
	me, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", 401)
		return
	}
	counts, err := repo.Unread(me)
	if err != nil {
		fail(w, err)
		return
	}
	jsonReply(w, 200, counts)
}

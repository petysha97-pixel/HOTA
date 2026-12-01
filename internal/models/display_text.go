package models

import (
	"HOTA/internal/textguard"
	"encoding/json"
)

// JSON-ответы ограничивают старый проблемный текст без изменения записей БД.
// Отдельный тип plain сохраняет поля и теги, но предотвращает рекурсивный вызов MarshalJSON.
// Пароли, токены, ссылки на репозитории и тексты сообщений чатов здесь не изменяются.

// MarshalJSON подготавливает отображаемые поля Stack для ответа API.
func (value Stack) MarshalJSON() ([]byte, error) {
	type plain Stack
	value.Description = textguard.Display(value.Description, 200, 4)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля UserResponse для ответа API.
func (value UserResponse) MarshalJSON() ([]byte, error) {
	type plain UserResponse
	value.Nickname = textguard.Display(value.Nickname, 20, 1)
	value.Name = textguard.Display(value.Name, 60, 1)
	value.About = textguard.Display(value.About, 200, 4)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля Project для ответа API.
func (value Project) MarshalJSON() ([]byte, error) {
	type plain Project
	value.Name = textguard.Display(value.Name, 50, 1)
	value.Description = textguard.Display(value.Description, 300, 6)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля Slot для ответа API.
func (value Slot) MarshalJSON() ([]byte, error) {
	type plain Slot
	value.Name = textguard.Display(value.Name, 50, 1)
	value.Description = textguard.Display(value.Description, 300, 6)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля ProjectCard для ответа API.
func (value ProjectCard) MarshalJSON() ([]byte, error) {
	type plain ProjectCard
	value.Name = textguard.Display(value.Name, 50, 1)
	value.Description = textguard.Display(value.Description, 300, 6)
	value.OwnerNickname = textguard.Display(value.OwnerNickname, 20, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля SlotShort для ответа API.
func (value SlotShort) MarshalJSON() ([]byte, error) {
	type plain SlotShort
	value.UserNickname = textguard.Display(value.UserNickname, 20, 1)
	value.Name = textguard.Display(value.Name, 50, 1)
	value.Description = textguard.Display(value.Description, 300, 6)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля SlotCard для ответа API.
func (value SlotCard) MarshalJSON() ([]byte, error) {
	type plain SlotCard
	value.Name = textguard.Display(value.Name, 50, 1)
	value.Description = textguard.Display(value.Description, 300, 6)
	value.ProjectName = textguard.Display(value.ProjectName, 50, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля RailProject для ответа API.
func (value RailProject) MarshalJSON() ([]byte, error) {
	type plain RailProject
	value.Name = textguard.Display(value.Name, 50, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля RailSlot для ответа API.
func (value RailSlot) MarshalJSON() ([]byte, error) {
	type plain RailSlot
	value.Name = textguard.Display(value.Name, 50, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля HistoryItem для ответа API.
func (value HistoryItem) MarshalJSON() ([]byte, error) {
	type plain HistoryItem
	value.ProjectName = textguard.Display(value.ProjectName, 50, 1)
	value.SlotName = textguard.Display(value.SlotName, 50, 1)
	value.OwnerNickname = textguard.Display(value.OwnerNickname, 20, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля Candidate для ответа API.
func (value Candidate) MarshalJSON() ([]byte, error) {
	type plain Candidate
	value.Nickname = textguard.Display(value.Nickname, 20, 1)
	value.Name = textguard.Display(value.Name, 60, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля ChatAuthor для ответа API.
func (value ChatAuthor) MarshalJSON() ([]byte, error) {
	type plain ChatAuthor
	value.DisplayName = textguard.Display(value.DisplayName, 60, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля ProjectChat для ответа API.
func (value ProjectChat) MarshalJSON() ([]byte, error) {
	type plain ProjectChat
	value.ProjectName = textguard.Display(value.ProjectName, 50, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля InboxInvite для ответа API.
func (value InboxInvite) MarshalJSON() ([]byte, error) {
	type plain InboxInvite
	value.ProjectName = textguard.Display(value.ProjectName, 50, 1)
	value.SlotName = textguard.Display(value.SlotName, 50, 1)
	value.OwnerNickname = textguard.Display(value.OwnerNickname, 20, 1)
	return json.Marshal(plain(value))
}

// MarshalJSON подготавливает отображаемые поля InboxNotification для ответа API.
func (value InboxNotification) MarshalJSON() ([]byte, error) {
	type plain InboxNotification
	value.ProjectName = textguard.Display(value.ProjectName, 50, 1)
	value.Text = textguard.Display(value.Text, 600, 6)
	return json.Marshal(plain(value))
}

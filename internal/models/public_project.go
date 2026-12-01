package models

import "time"

// Отдельный гостевой DTO: закрытые поля невозможно случайно включить в JSON.
type PublicProject struct {
	ID            int                 `json:"id"`
	Name          string              `json:"name"`
	Description   string              `json:"description"`
	Status        string              `json:"status"`
	Privacy       string              `json:"privacy"`
	CreatAt       time.Time           `json:"creatAt"`
	OwnerID       int                 `json:"ownerID"`
	OwnerNickname string              `json:"ownerNickname"`
	Slots         []PublicProjectSlot `json:"slots"`
	Counts        ProjectCounts       `json:"counts"`
	Images        []ProjectImage      `json:"images"`
	Activity      ProjectActivity     `json:"activity"`
}
type PublicProjectSlot struct {
	ID           int           `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Rolle        string        `json:"rolle"`
	Status       string        `json:"status"`
	UserID       *int          `json:"userID"`
	UserNickname string        `json:"userNickname,omitempty"`
	UserStack    []UserStackID `json:"userStack"`
	Stack        []UserStackID `json:"stack"`
}

package slot

import (
	"HOTA/internal/models"
	slotRepo "HOTA/internal/repositories/project/slot"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// Владелец снимает кандидата со знакомства. Самостоятельный выход здесь не предусмотрен.
func RemoveSlotMember(w http.ResponseWriter, r *http.Request) {
	slot, project, ok := ownerSlot(w, r)
	if !ok {
		return
	}
	if slot.Status != "open" && slot.Status != "review" {
		http.Error(w, "Слот закрыт, разработчика нельзя снять", http.StatusConflict)
		return
	}
	err := slotRepo.RemoveSlotCandidate(slot.ID, project.OwnerID)
	if errors.Is(err, slotRepo.ErrRemoveMemberConflict) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("Ошибка снятия кандидата: %v", err)
		http.Error(w, "Ошибка снятия кандидата", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ApplicationResponse{Message: "Разработчик снят со слота"})
}

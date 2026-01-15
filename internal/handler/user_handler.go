package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"sms-store/internal/repository"
	"strings"
)

type MessageHandler struct {
	repo *repository.MessageRepo
}

func NewMessageHandler(newRepo *repository.MessageRepo) *MessageHandler {
	return &MessageHandler{repo: newRepo}
}

func (h *MessageHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 5 || parts[4] != "messages" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	userID := parts[3]

	messages, err := h.repo.RetreiveById(context.Background(), userID)
	if err != nil {
		http.Error(w, "failed to fetch messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

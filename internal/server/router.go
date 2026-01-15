package server

import (
	"net/http"

	"sms-store/internal/handler"
)

func RegisterRoutes(h *handler.MessageHandler) {
	http.HandleFunc("/v1/user/", h.GetMessages)
}

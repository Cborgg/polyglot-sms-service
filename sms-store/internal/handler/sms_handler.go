package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/sms-store/internal/service"
)

type SmsHandler struct {
	service service.SmsService
}

func NewSmsHandler(service service.SmsService) *SmsHandler {
	return &SmsHandler{service: service}
}

func (h *SmsHandler) GetUserMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract userID from path: /v1/user/{userId}/messages
	path := strings.TrimPrefix(r.URL.Path, "/v1/user/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 || parts[1] != "messages" {
		http.Error(w, "Invalid path format", http.StatusBadRequest)
		return
	}

	userID := parts[0]
	if userID == "" {
		http.Error(w, "UserID is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messages, err := h.service.GetUserMessages(ctx, userID)
	if err != nil {
		log.Printf("Error fetching messages: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"userId":   userID,
		"count":    len(messages),
		"messages": messages,
	})
}

func (h *SmsHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

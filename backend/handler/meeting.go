package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/AndooBomber/cloudflare-realtime-poc/backend/realtimekit"
)

// MeetingHandler handles meeting-related HTTP requests
type MeetingHandler struct {
	client *realtimekit.Client
}

// NewMeetingHandler creates a new MeetingHandler
func NewMeetingHandler(client *realtimekit.Client) *MeetingHandler {
	return &MeetingHandler{client: client}
}

// CreateMeetingRequest is the request body for creating a meeting
type CreateMeetingRequest struct {
	Title string `json:"title"`
}

// JoinMeetingRequest is the request body for joining a meeting
type JoinMeetingRequest struct {
	ParticipantName string `json:"participant_name"`
}

// ErrorResponse is the error response format
type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// CreateMeeting handles POST /api/meetings
func (h *MeetingHandler) CreateMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req CreateMeetingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Title == "" {
		req.Title = "Untitled Meeting"
	}

	meeting, err := h.client.CreateMeeting(r.Context(), req.Title)
	if err != nil {
		log.Printf("Failed to create meeting: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to create meeting")
		return
	}

	writeJSON(w, http.StatusCreated, meeting)
}

// GetMeeting handles GET /api/meetings/{id}
func (h *MeetingHandler) GetMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	meetingID := r.PathValue("id")
	if meetingID == "" {
		writeError(w, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	meeting, err := h.client.GetMeeting(r.Context(), meetingID)
	if err != nil {
		log.Printf("Failed to get meeting: %v", err)
		writeError(w, http.StatusNotFound, "Meeting not found")
		return
	}

	writeJSON(w, http.StatusOK, meeting)
}

// ListMeetings handles GET /api/meetings
func (h *MeetingHandler) ListMeetings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	meetings, err := h.client.ListMeetings(r.Context())
	if err != nil {
		log.Printf("Failed to list meetings: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to list meetings")
		return
	}

	writeJSON(w, http.StatusOK, meetings)
}

// ListPresets handles GET /api/presets
func (h *MeetingHandler) ListPresets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	presets, err := h.client.ListPresets(r.Context())
	if err != nil {
		log.Printf("Failed to list presets: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to list presets")
		return
	}

	writeJSON(w, http.StatusOK, presets)
}

// JoinMeeting handles POST /api/meetings/{id}/join
func (h *MeetingHandler) JoinMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	meetingID := r.PathValue("id")
	if meetingID == "" {
		writeError(w, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	var req JoinMeetingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ParticipantName == "" {
		writeError(w, http.StatusBadRequest, "Participant name is required")
		return
	}

	token, err := h.client.AddParticipant(r.Context(), meetingID, req.ParticipantName)
	if err != nil {
		log.Printf("Failed to add participant: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to join meeting")
		return
	}

	writeJSON(w, http.StatusOK, token)
}

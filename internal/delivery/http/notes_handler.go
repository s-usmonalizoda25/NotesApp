package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/s-usmonalizoda25/NotesApp/internal/domain"
	"github.com/s-usmonalizoda25/NotesApp/internal/service"
)

type ErrorMsg struct {
	Message string `json:"message"`
}

type NotesHandler struct {
	Service service.NoteService
}

func NewNotesHandler(s service.NoteService) *NotesHandler {
	return &NotesHandler{Service: s}
}

func JSONError(w http.ResponseWriter, err any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(err)
}

func (h *NotesHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	type createNoteRequest struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	var req createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONError(w, ErrorMsg{Message: err.Error()}, http.StatusBadRequest)
		return
	}
	note := &domain.Note{Title: req.Title, Content: req.Content}
	createdNote, err := h.Service.CreateNote(note)
	if err != nil {
		JSONError(w, ErrorMsg{Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"note_id": int64(createdNote.ID)})
}

func (h *NotesHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := h.Service.GetAllNotes()
	if err != nil {
		JSONError(w, ErrorMsg{Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"items": notes})
}

func (h *NotesHandler) PatchNote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	var req struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	note, err := h.Service.UpdatePartialNote(domain.NoteID(id), req.Title, req.Content)
	if err != nil {
		JSONError(w, ErrorMsg{Message: "не найдено"}, http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(note)
}

func (h *NotesHandler) ReplaceNote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	note := &domain.Note{ID: domain.NoteID(id), Title: req.Title, Content: req.Content}
	upd, _ := h.Service.ReplaceNote(domain.NoteID(id), note)
	json.NewEncoder(w).Encode(upd)
}

func (h *NotesHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	h.Service.DeleteNote(domain.NoteID(id))
	w.WriteHeader(http.StatusOK)
}

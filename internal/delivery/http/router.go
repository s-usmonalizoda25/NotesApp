package http

import (
	"net/http"
)

func NewAppRouter(handler *NotesHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/notes", handler.CreateNote)
	mux.HandleFunc("GET /api/v1/notes", handler.GetNotes)

	mux.HandleFunc("PATCH /api/v1/notes/{id}", handler.PatchNote)
	mux.HandleFunc("PUT /api/v1/notes/{id}", handler.ReplaceNote)
	mux.HandleFunc("DELETE /api/v1/notes/{id}", handler.DeleteNote)

	return mux
}

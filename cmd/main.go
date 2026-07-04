package main

import (
	"log/slog"
	"net/http"

	"github.com/s-usmonalizoda25/NotesApp/internal/adapters"
	delivery "github.com/s-usmonalizoda25/NotesApp/internal/delivery/http"
	"github.com/s-usmonalizoda25/NotesApp/internal/repository"
	"github.com/s-usmonalizoda25/NotesApp/internal/service"
)

func main() {
	notesRepo := repository.NewInMemoryNoteRepository()
	notifier := adapters.NewSlackNotificationAdapter("https://example.com/hook")
	notesService := service.NewNoteService(notesRepo, notifier)
	notesHandler := delivery.NewNotesHandler(notesService)
	router := delivery.NewAppRouter(notesHandler)
	const addr = ":8080"
	server := http.Server{
		Addr:    addr,
		Handler: router,
	}
	slog.Info("Сервер запущен", "address", addr)
	server.ListenAndServe()
}

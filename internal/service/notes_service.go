package service

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/s-usmonalizoda25/NotesApp/internal/adapters"
	"github.com/s-usmonalizoda25/NotesApp/internal/domain"
	"github.com/s-usmonalizoda25/NotesApp/internal/repository"
)

type NoteService interface {
	CreateNote(note *domain.Note) (*domain.Note, error)
	GetAllNotes() ([]*domain.Note, error)
	UpdatePartialNote(id domain.NoteID, title *string, content *string) (*domain.Note, error)
	ReplaceNote(id domain.NoteID, note *domain.Note) (*domain.Note, error)
	DeleteNote(id domain.NoteID) error
}

var _ NoteService = (*NoteServiceImpl)(nil)

type NoteServiceImpl struct {
	repo     repository.NotesRepository
	notifier adapters.NotificationAdapter
}

func NewNoteService(
	repo repository.NotesRepository,
	notifier adapters.NotificationAdapter,
) *NoteServiceImpl {
	return &NoteServiceImpl{
		repo:     repo,
		notifier: notifier,
	}
}

func (s *NoteServiceImpl) CreateNote(note *domain.Note) (*domain.Note, error) {
	createdNote, err := s.repo.Create(note)
	if err != nil {
		return nil, fmt.Errorf("notes_service: не удалось создать заметку %w", err)
	}
	err = s.notifier.SendNotification("Создана новая заметка: " + createdNote.Title)
	if err != nil {
		slog.Warn("notes_service: не удалось отправить уведомление", "note_id", strconv.Itoa(int(note.ID)),
			"error", err.Error(),
		)
	}
	return createdNote, nil
}

func (s *NoteServiceImpl) GetAllNotes() ([]*domain.Note, error) {
	return s.repo.GetAll()
}

func (s *NoteServiceImpl) UpdatePartialNote(id domain.NoteID, title *string, content *string) (*domain.Note, error) {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if title != nil {
		note.Title = *title
	}
	if content != nil {
		note.Content = *content
	}

	return s.repo.Update(note)
}

func (s *NoteServiceImpl) ReplaceNote(id domain.NoteID, note *domain.Note) (*domain.Note, error) {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	note.ID = id
	return s.repo.Update(note)
}

func (s *NoteServiceImpl) DeleteNote(id domain.NoteID) error {
	return s.repo.Delete(id)
}

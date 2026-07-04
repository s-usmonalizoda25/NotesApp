package repository

import (
	"slices"
	"sync"

	"github.com/s-usmonalizoda25/NotesApp/internal/domain"
)

type NotesRepository interface {
	Create(note *domain.Note) (*domain.Note, error)
	GetAll() ([]*domain.Note, error)
	GetByID(id domain.NoteID) (*domain.Note, error)
	Update(note *domain.Note) (*domain.Note, error)
	Delete(id domain.NoteID) error
}

var _ NotesRepository = (*InMemoryNoteRepository)(nil)

type InMemoryNoteRepository struct {
	mx           sync.Mutex
	storage      []*domain.Note
	serialNoteID int
}

func NewInMemoryNoteRepository() *InMemoryNoteRepository {
	return &InMemoryNoteRepository{storage: make([]*domain.Note, 0, 1000)}
}

func (repo *InMemoryNoteRepository) Create(note *domain.Note) (*domain.Note, error) {
	repo.mx.Lock()
	defer repo.mx.Unlock()

	repo.serialNoteID++
	note.ID = domain.NoteID(repo.serialNoteID)
	repo.storage = append(repo.storage, note)

	return note, nil
}

func (repo *InMemoryNoteRepository) GetAll() ([]*domain.Note, error) {
	repo.mx.Lock()
	defer repo.mx.Unlock()

	result := make([]*domain.Note, len(repo.storage))

	for i, note := range repo.storage {
		copy := *note
		result[i] = &copy
	}

	return result, nil
}

func (repo *InMemoryNoteRepository) GetByID(id domain.NoteID) (*domain.Note, error) {
	repo.mx.Lock()
	defer repo.mx.Unlock()

	idx := slices.IndexFunc(repo.storage, func(note *domain.Note) bool {
		return note.ID == id
	})

	if idx == -1 {
		return nil, domain.ErrNoteFound
	}

	copy := *repo.storage[idx]
	return &copy, nil
}

func (repo *InMemoryNoteRepository) Update(note *domain.Note) (*domain.Note, error) {
	repo.mx.Lock()
	defer repo.mx.Unlock()

	idx := slices.IndexFunc(repo.storage, func(n *domain.Note) bool {
		return n.ID == note.ID
	})

	if idx == -1 {
		return nil, domain.ErrNoteFound
	}

	repo.storage[idx] = note
	return note, nil
}

func (repo *InMemoryNoteRepository) Delete(id domain.NoteID) error {
	repo.mx.Lock()
	defer repo.mx.Unlock()

	idx := slices.IndexFunc(repo.storage, func(n *domain.Note) bool {
		return n.ID == id
	})

	if idx == -1 {
		return domain.ErrNoteFound
	}

	repo.storage = append(repo.storage[:idx], repo.storage[idx+1:]...)
	return nil
}

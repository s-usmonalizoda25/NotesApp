package domain

import "errors"

type NoteID int64

type Note struct {
	ID      NoteID
	Title   string
	Content string
}

var ErrNoteFound = errors.New("заметка не найдена")
var ErrInvalidID = errors.New("некорректный ID")

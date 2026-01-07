package main

import (
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type Store struct {
	mu     sync.RWMutex
	Boards map[string]*Board
}

func NewStore() *Store {
	return &Store{
		Boards: make(map[string]*Board),
	}
}

func (s *Store) CreateBoard(title string) *Board {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	board := &Board{
		ID:    id,
		Title: title,
		Lists: []List{},
	}
	s.Boards[id] = board
	return board
}

func (s *Store) GetBoards() []*Board {
	s.mu.RLock()
	defer s.mu.RUnlock()

	boards := []*Board{}
	for _, b := range s.Boards {
		boards = append(boards, b)
	}
	return boards
}

func (s *Store) GetBoard(id string) (*Board, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if board, ok := s.Boards[id]; ok {
		return board, nil
	}
	return nil, errors.New("board not found")
}

func (s *Store) CreateList(boardID string, title string) (*List, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	board, ok := s.Boards[boardID]
	if !ok {
		return nil, errors.New("board not found")
	}

	id := uuid.New().String()
	list := List{
		ID:    id,
		Title: title,
		Cards: []Card{},
	}
	board.Lists = append(board.Lists, list)
	return &list, nil
}

func (s *Store) CreateCard(boardID string, listName string, title string) (*Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	board, ok := s.Boards[boardID]
	if !ok {
		return nil, errors.New("board not found")
	}

	for i, list := range board.Lists {
		if list.Title == listName {
			id := uuid.New().String()
			card := Card{
				ID:    id,
				Title: title,
			}
			board.Lists[i].Cards = append(board.Lists[i].Cards, card)
			return &card, nil
		}
	}
	return nil, fmt.Errorf("list '%s' not found", listName)
}

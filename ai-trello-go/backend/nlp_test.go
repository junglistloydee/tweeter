package main

import (
	"testing"
)

func TestProcessCommand(t *testing.T) {
	store := NewStore()
	board := store.CreateBoard("Test Board")

	// Test Create List
	_, err := ProcessCommand(store, board.ID, "Create list 'Todo'")
	if err != nil {
		t.Errorf("Failed to create list: %v", err)
	}

	if len(board.Lists) != 1 {
		t.Errorf("Expected 1 list, got %d", len(board.Lists))
	}
	if board.Lists[0].Title != "Todo" {
		t.Errorf("Expected list title 'Todo', got '%s'", board.Lists[0].Title)
	}

	// Test Add Card
	_, err = ProcessCommand(store, board.ID, "Add card 'Buy Milk' to 'Todo'")
	if err != nil {
		t.Errorf("Failed to create card: %v", err)
	}

	if len(board.Lists[0].Cards) != 1 {
		t.Errorf("Expected 1 card, got %d", len(board.Lists[0].Cards))
	}
	if board.Lists[0].Cards[0].Title != "Buy Milk" {
		t.Errorf("Expected card title 'Buy Milk', got '%s'", board.Lists[0].Cards[0].Title)
	}

	// Test Unknown Command
	_, err = ProcessCommand(store, board.ID, "Dance around")
	if err == nil {
		t.Error("Expected error for unknown command, got nil")
	}
}

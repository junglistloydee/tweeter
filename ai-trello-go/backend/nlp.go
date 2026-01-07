package main

import (
	"errors"
	"regexp"
	"strings"
)

func ProcessCommand(store *Store, boardID string, command string) (interface{}, error) {
	command = strings.TrimSpace(command)

	// Create List: "Create list 'Todo'" or "Add list 'Doing'"
	// Regex matches: (Create|Add) list ['"]?(.+?)['"]?$
	listRegex := regexp.MustCompile(`(?i)(create|add)\s+list\s+['"]?(.+?)['"]?$`)
	if matches := listRegex.FindStringSubmatch(command); len(matches) > 2 {
		listName := matches[2]
		return store.CreateList(boardID, listName)
	}

	// Create Card: "Add card 'Buy milk' to 'Todo'" or "Create card 'Fix bug' in 'Doing'"
	// Regex matches: (Create|Add) card ['"]?(.+?)['"]? (to|in) ['"]?(.+?)['"]?$
	cardRegex := regexp.MustCompile(`(?i)(create|add)\s+card\s+['"]?(.+?)['"]?\s+(to|in)\s+['"]?(.+?)['"]?$`)
	if matches := cardRegex.FindStringSubmatch(command); len(matches) > 4 {
		cardTitle := matches[2]
		listName := matches[4]
		return store.CreateCard(boardID, listName, cardTitle)
	}

	return nil, errors.New("command not understood")
}

package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	d := newDeck()

	if len(d) != 52 {
		t.Errorf("Expected deck length of 52, but got %v", len(d))
	}

	if d[0] != "Ace of Spades" {
		t.Errorf("Expected first card of Ace of Spades, but got %v", d[0])
	}

	if d[len(d) - 1] != "King of Clubs" {
		t.Errorf("Expected last card of Four of Clubs, but got %v", d[len(d) - 1])
	}
}

func TestSaveAndNewDeckFromFile(t *testing.T) {	
	os.Remove("_decktesting")
	d := newDeck() 
	err := d.saveToFile("_decktesting")

	if err != nil {
		t.Errorf("Unable to create _decktesting file")
	}

	newDeck := newDeckFromFile("_decktesting")

	if len(newDeck) == 0 {
		t.Errorf("New deck wasn't create from the file _decktesting")
	}

	os.Remove("_decktesting")
}
package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

// create a new type of 'deck'
// which is a slice of strings
type deck []string

func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}

// A deck has 52 cards 
func newDeck() deck {
	cards := deck{}

	cardSuits := []string{"Spades", "Hearts", "Diamonds", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Jack", "Queen", "King"}

	for _, suit := range cardSuits {
		for _, value := range cardValues {
			cards = append(cards, value + " of " + suit)
		}
	} 

	return cards
}

func deal(d deck, handSize int) (deck, deck) {
	return d[:handSize], d[handSize:] 
}

func (d deck) toString() string {
	return strings.Join(d, ",") // If deck were a struct or a different type, you would need to convert it using `[]string(d)``.
}

func (d deck) saveToFile(filename string) error {
	deckString := d.toString()
	data := []byte(deckString)

	return os.WriteFile(filename, data, 0666)
}

func newDeckFromFile(filename string) (deck) {
	byteSlice, err := os.ReadFile(filename)
	if err != nil  {
		// Option #1 - log the error and return a call to newDeck()
		// Option #2 - log the error and entirely quit the program
		fmt.Println("An error has ocurred reading a file:", err)
		os.Exit(1)
	}

	stringSlice := strings.Split(string(byteSlice), ",")

	return deck(stringSlice)
}

func (d deck) shuffle() {
	for i := range d {
		newPosition := rand.Intn(len(d))
		d[i], d[newPosition] = d[newPosition], d[i]
	}
}
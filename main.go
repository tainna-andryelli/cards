package main

func main() {
	cards := newDeck()
	hand, _ := deal(cards, 5)

	hand.shuffle()
	hand.print()
	// remainingCards.print()

	// hand.saveToFile("deck_hand")
	// newDeck := newDeckFromFile("deck_hand")
	// newDeck.print()		
}  



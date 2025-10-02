package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := len(deck) / players

	for i := 0; i < players; i++ {
		start := i * cardsPerPlayer
		end := start + cardsPerPlayer
		hand := deck[start:end]

		fmt.Printf("Player %d: ", i+1)
		for j, card := range hand {
			if j > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%d", card)
		}
		fmt.Printf("\n")
	}
}

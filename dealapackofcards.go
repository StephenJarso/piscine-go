package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := 3
	players := 4

	for i := 0; i < players; i++ {
		fmt.Printf("Player %d: ", i+1)
		for j := 0; j < cardsPerPlayer; j++ {
			card := deck[i*cardsPerPlayer+j]
			if j == cardsPerPlayer-1 {
				fmt.Printf("%d", card)
			} else {
				fmt.Printf("%d, ", card)
			}
		}
		z01.PrintRune('\n')
	}
}

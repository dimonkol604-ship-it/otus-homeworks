package main

import "fmt"

func main() {
	var size int
	fmt.Print("Введите размер доски: ")
	fmt.Scanln(&size)

	var whitePlayer, blackPlayer string
	fmt.Print("Имя игрока за белых: ")
	fmt.Scan(&whitePlayer)
	fmt.Print("Имя игрока за чёрных: ")
	fmt.Scan(&blackPlayer)

	whitePieces := []rune{'♖', '♘', '♗', '♕', '♔', '♗', '♘', '♖'}
	blackPieces := []rune{'♜', '♞', '♝', '♛', '♚', '♝', '♞', '♜'}

	fmt.Print("    ")
	for j := 0; j < size; j++ {
		fmt.Printf(" %c ", 'a'+j)
	}
	fmt.Println()

	for i := 0; i < size; i++ {
		rowNumber := size - i
		fmt.Printf("%2d ", rowNumber)

		for j := 0; j < size; j++ {
			if i == 0 {
				fmt.Printf(" %c ", blackPieces[j%len(blackPieces)])
			} else if i == 1 {
				fmt.Print(" ♟ ")
			} else if i == size-2 {
				fmt.Print(" ♙ ")
			} else if i == size-1 {
				fmt.Printf(" %c ", whitePieces[j%len(whitePieces)])
			} else {
				if (i+j)%2 == 0 {
					fmt.Print(" . ")
				} else {
					fmt.Print("   ")
				}
			}
		}

		if i == 1 {
			fmt.Print(" ", blackPlayer)
		}
		if i == size-2 {
			fmt.Print(" ", whitePlayer)
		}

		fmt.Println()
	}
}

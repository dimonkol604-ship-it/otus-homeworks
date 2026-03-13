package main

import (
	"fmt"
	"otus_homework/internal/model"
)

func main() {
	var size int
	fmt.Print("Введите размер доски: ")
	fmt.Scanln(&size)

	board := model.NewBoard(size)

	var whiteName, blackName string
	fmt.Print("Имя игрока за белых: ")
	fmt.Scanln(&whiteName)
	fmt.Print("Имя игрока за чёрных: ")
	fmt.Scanln(&blackName)

	whitePlayer := model.NewPlayer(whiteName, "white")
	blackPlayer := model.NewPlayer(blackName, "black")

	game := model.Game{
		WhitePlayer: whitePlayer,
		BlackPlayer: blackPlayer,
		Board:       board,
		Moves:       []model.Move{},
	}

	whitePieces := []rune{'♖', '♘', '♗', '♕', '♔', '♗', '♘', '♖'}
	blackPieces := []rune{'♜', '♞', '♝', '♛', '♚', '♝', '♞', '♜'}

	fmt.Print("    ")
	for j := 0; j < board.GetSize(); j++ {
		fmt.Printf(" %c ", 'a'+j)
	}
	fmt.Println()

	for i := 0; i < board.GetSize(); i++ {
		rowNumber := board.GetSize() - i
		fmt.Printf("%2d ", rowNumber)

		for j := 0; j < board.GetSize(); j++ {
			if i == 0 {
				fmt.Printf(" %c ", blackPieces[j%len(blackPieces)])
			} else if i == 1 {
				fmt.Print(" ♟ ")
			} else if i == board.GetSize()-2 {
				fmt.Print(" ♙ ")
			} else if i == board.GetSize()-1 {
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
			fmt.Print(" ", blackPlayer.GetName())
		}
		if i == board.GetSize()-2 {
			fmt.Print(" ", whitePlayer.GetName())
		}

		fmt.Println()
	}

	move := model.Move{FromX: 1, FromY: 2, ToX: 3, ToY: 4}
	game.Moves = append(game.Moves, move)
	fmt.Println("Первый ход добавлен:", game.Moves[0])
}

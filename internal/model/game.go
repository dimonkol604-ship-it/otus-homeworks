package model

type Game struct {
	WhitePlayer Player
	BlackPlayer Player
	Board       Board
	Moves       []Move
}

func NewGame(white Player, black Player, board Board) Game {
	return Game{
		WhitePlayer: white,
		BlackPlayer: black,
		Board:       board,
		Moves:       []Move{},
	}
}

func (g *Game) AddMove(move Move) {
	g.Moves = append(g.Moves, move)
}

func (g Game) GetBoard() Board {
	return g.Board
}

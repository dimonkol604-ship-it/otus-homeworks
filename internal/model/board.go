package model

type Board struct {
	size int
}

func NewBoard(size int) Board {
	return Board{
		size: size,
	}
}

func (b Board) GetSize() int {
	return b.size
}

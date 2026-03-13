package model

type Player struct {
	name  string
	color string
}

func NewPlayer(name string, color string) Player {
	return Player{
		name:  name,
		color: color,
	}
}

func (p Player) GetName() string {
	return p.name
}

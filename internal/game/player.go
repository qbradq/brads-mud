package game

// Player encapsulates a player's basic data and functions.
type Player struct {
	// Name is the name of the player, non-unique
	Name string `json:"name"`
	// MaxHP is the maximum hp value
	MaxHP int `json:"max_hp"`
	// HP is the current hp value
	HP int `json:"hp"`
	// MaxAP is the maximum ap value
	MaxAP int `json:"max_ap"`
	// AP is the current ap value
	AP int `json:"ap"`
}

// NewPlayer returns a new Player object ready for use.
func NewPlayer() *Player {
	return &Player{
		Name:  "",
		MaxHP: 100,
		HP:    100,
		MaxAP: 100,
		AP:    100,
	}
}

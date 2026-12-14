package models

type Player struct {
	ID          uint64
	Name        string
	GamesPlayed uint64
	Goals       uint64
	BestScore   uint64
}

type Game struct {
	ID       uint64
	PlayerID uint64
	Shots    uint64
	Goals    uint64
	Status   string
}

type GameFinished struct {
	Type     string `json:"type"`
	GameID   uint64 `json:"gameId"`
	PlayerID uint64 `json:"playerId"`
	Goals    uint64 `json:"goals"`
}

type ShotInput struct {
	Direction string
	TargetX   *int32
	TargetY   *int32
	Power     *int32
}

type Shot struct {
	ID              uint64
	GameID          uint64
	Direction       string
	KeeperDirection string
	IsGoal          bool

	TargetX     int32
	TargetY     int32
	Power       int32
	ActualX     float64
	ActualY     float64
	KeeperZone  int32
	Result      string
	KeeperX     float64
	KeeperY     float64
	BallSpeed   float64
	FlightTime  float64
	Spread      float64
	KeeperReach float64
}

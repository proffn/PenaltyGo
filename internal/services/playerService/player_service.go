package playerService

import (
	"context"
	"sync"

	"github.com/proffn/PenaltyGo/internal/models"
)

type PlayerStorage interface {
	GetPlayer(ctx context.Context, id uint64) (*models.Player, error)
	CreatePlayer(ctx context.Context, player *models.Player) (uint64, error)
	UpdateStatistics(ctx context.Context, event *models.GameFinished) error
	GetLeaderboard(ctx context.Context) ([]*models.Player, error)
}

type LeaderboardCache interface {
	GetLeaderboard(ctx context.Context) ([]*models.Player, error)
	SetLeaderboard(ctx context.Context, players []*models.Player) error
	DeleteLeaderboard(ctx context.Context) error
}

type PlayerService struct {
	playerStorage PlayerStorage
	cache         LeaderboardCache
	minNameLen    int
	maxNameLen    int
	leaderboardMu sync.Mutex
}

func NewPlayerService(playerStorage PlayerStorage, cache LeaderboardCache, minNameLen, maxNameLen int) *PlayerService {
	return &PlayerService{
		playerStorage: playerStorage,
		cache:         cache,
		minNameLen:    minNameLen,
		maxNameLen:    maxNameLen,
	}
}

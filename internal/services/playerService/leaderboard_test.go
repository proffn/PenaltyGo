package playerService

import (
	"errors"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/services/playerService/mocks"
	"gotest.tools/v3/assert"
)

func (s *PlayerServiceSuite) TestGetLeaderboardFromCache() {
	cache := mocks.NewLeaderboardCache(s.T())
	service := NewPlayerService(s.playerStorage, cache, 1, 50)

	players := []*models.Player{
		{
			ID:        1,
			Name:      "Никита",
			BestScore: 4,
		},
	}

	cache.EXPECT().GetLeaderboard(s.ctx).Return(players, nil).Once()

	result, err := service.GetLeaderboard(s.ctx)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), result, players)
}

func (s *PlayerServiceSuite) TestGetLeaderboardFromStorage() {
	cache := mocks.NewLeaderboardCache(s.T())
	service := NewPlayerService(s.playerStorage, cache, 1, 50)

	players := []*models.Player{
		{
			ID:        1,
			Name:      "Никита",
			BestScore: 4,
		},
	}

	cache.EXPECT().GetLeaderboard(s.ctx).Return(nil, nil).Once()
	s.playerStorage.EXPECT().GetLeaderboard(s.ctx).Return(players, nil).Once()
	cache.EXPECT().SetLeaderboard(s.ctx, players).Return(nil).Once()

	result, err := service.GetLeaderboard(s.ctx)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), result, players)
}

func (s *PlayerServiceSuite) TestGetLeaderboardCacheError() {
	cache := mocks.NewLeaderboardCache(s.T())
	service := NewPlayerService(s.playerStorage, cache, 1, 50)

	players := []*models.Player{
		{
			ID:        1,
			Name:      "Никита",
			BestScore: 4,
		},
	}

	cacheErr := errors.New("redis error")

	cache.EXPECT().GetLeaderboard(s.ctx).Return(nil, cacheErr).Once()
	s.playerStorage.EXPECT().GetLeaderboard(s.ctx).Return(players, nil).Once()
	cache.EXPECT().SetLeaderboard(s.ctx, players).Return(cacheErr).Once()

	result, err := service.GetLeaderboard(s.ctx)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), result, players)
}

func (s *PlayerServiceSuite) TestGetLeaderboardStorageError() {
	cache := mocks.NewLeaderboardCache(s.T())
	service := NewPlayerService(s.playerStorage, cache, 1, 50)

	wantErr := errors.New("storage error")

	cache.EXPECT().GetLeaderboard(s.ctx).Return(nil, nil).Once()
	s.playerStorage.EXPECT().GetLeaderboard(s.ctx).Return(nil, wantErr).Once()

	_, err := service.GetLeaderboard(s.ctx)

	assert.ErrorIs(s.T(), err, wantErr)
}

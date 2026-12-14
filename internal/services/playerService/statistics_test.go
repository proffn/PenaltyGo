package playerService

import (
	"errors"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/services/playerService/mocks"
	"gotest.tools/v3/assert"
)

func (s *PlayerServiceSuite) TestUpdateStatisticsSuccess() {
	cache := mocks.NewLeaderboardCache(s.T())
	service := NewPlayerService(s.playerStorage, cache, 1, 50)

	event := &models.GameFinished{
		GameID:   1,
		PlayerID: 1,
		Goals:    4,
	}

	s.playerStorage.EXPECT().UpdateStatistics(s.ctx, event).Return(nil).Once()
	cache.EXPECT().DeleteLeaderboard(s.ctx).Return(nil).Once()

	err := service.UpdateStatistics(s.ctx, event)

	assert.NilError(s.T(), err)
}

func (s *PlayerServiceSuite) TestUpdateStatisticsStorageError() {
	event := &models.GameFinished{
		GameID:   1,
		PlayerID: 1,
		Goals:    3,
	}

	wantErr := errors.New("storage error")

	s.playerStorage.EXPECT().UpdateStatistics(s.ctx, event).Return(wantErr).Once()

	err := s.playerService.UpdateStatistics(s.ctx, event)

	assert.ErrorIs(s.T(), err, wantErr)
}

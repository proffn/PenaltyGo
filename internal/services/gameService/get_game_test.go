package gameService

import (
	"errors"

	"github.com/proffn/PenaltyGo/internal/models"
	"gotest.tools/v3/assert"
)

func (s *GameServiceSuite) TestGetGameSuccess() {
	game := &models.Game{
		ID:       1,
		PlayerID: 1,
		Status:   "ACTIVE",
	}

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(game, nil).Once()

	result, err := s.gameService.GetGame(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), result, game)
}

func (s *GameServiceSuite) TestGetGameError() {
	wantErr := errors.New("game not found")

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(nil, wantErr).Once()

	_, err := s.gameService.GetGame(s.ctx, 1)

	assert.ErrorIs(s.T(), err, wantErr)
}

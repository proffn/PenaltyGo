package gameService

import (
	"context"
	"errors"
	"testing"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/services/gameService/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type GameServiceSuite struct {
	suite.Suite
	ctx         context.Context
	gameStorage *mocks.GameStorage
	gameService *GameService
}

func (s *GameServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.gameStorage = mocks.NewGameStorage(s.T())
	s.gameService = NewGameService(s.gameStorage, nil)
}

func (s *GameServiceSuite) TestMakeShotSuccess() {
	game := &models.Game{
		ID:       1,
		PlayerID: 1,
		Status:   "ACTIVE",
	}

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(game, nil).Once()

	s.gameStorage.EXPECT().SaveShot(
		s.ctx, game, mock.Anything,
	).Return(nil).Once()

	x, y, power := int32(-80), int32(75), int32(65)
	result, shot, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{
		TargetX: &x, TargetY: &y, Power: &power,
	})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), result.Shots, uint64(1))
	assert.Equal(s.T(), result.Status, "ACTIVE")
	assert.Equal(s.T(), shot.GameID, uint64(1))
	assert.Equal(s.T(), shot.Direction, "LEFT")
	assert.Equal(s.T(), shot.TargetX, x)
	assert.Equal(s.T(), shot.TargetY, y)
	assert.Equal(s.T(), shot.Power, power)
	assert.Check(s.T(), shot.KeeperZone >= 1 && shot.KeeperZone <= 9)
	assert.Equal(s.T(), shot.IsGoal, shot.Result == "GOAL")

	if shot.IsGoal {
		assert.Equal(s.T(), result.Goals, uint64(1))
	} else {
		assert.Equal(s.T(), result.Goals, uint64(0))
	}
}

func (s *GameServiceSuite) TestMakeLastShot() {
	game := &models.Game{
		ID:       1,
		PlayerID: 1,
		Shots:    4,
		Goals:    2,
		Status:   "ACTIVE",
	}

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(game, nil).Once()

	s.gameStorage.EXPECT().SaveShot(
		s.ctx, game, mock.Anything,
	).Return(nil).Once()

	result, shot, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{Direction: "RIGHT"})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), result.Shots, uint64(5))
	assert.Equal(s.T(), result.Status, "FINISHED")

	if shot.IsGoal {
		assert.Equal(s.T(), result.Goals, uint64(3))
	} else {
		assert.Equal(s.T(), result.Goals, uint64(2))
	}
}

func (s *GameServiceSuite) TestMakeShotInvalidDirection() {
	_, _, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{Direction: "UP"})

	assert.ErrorIs(s.T(), err, models.ErrInvalidDirection)
}

func (s *GameServiceSuite) TestMakeShotFinishedGame() {
	game := &models.Game{
		ID:     1,
		Shots:  5,
		Goals:  3,
		Status: "FINISHED",
	}

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(game, nil).Once()

	_, _, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{Direction: "CENTER"})

	assert.ErrorIs(s.T(), err, models.ErrGameConflict)
}

func (s *GameServiceSuite) TestMakeShotGetGameError() {
	wantErr := errors.New("game not found")

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(nil, wantErr).Once()

	_, _, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{Direction: "LEFT"})

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *GameServiceSuite) TestMakeShotSaveError() {
	game := &models.Game{
		ID:     1,
		Status: "ACTIVE",
	}

	wantErr := errors.New("save error")

	s.gameStorage.EXPECT().GetGame(s.ctx, uint64(1)).Return(game, nil).Once()

	s.gameStorage.EXPECT().SaveShot(
		s.ctx, game, mock.Anything,
	).Return(wantErr).Once()

	_, _, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{Direction: "CENTER"})

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestGameServiceSuite(t *testing.T) {
	suite.Run(t, new(GameServiceSuite))
}

func (s *GameServiceSuite) TestMakeShotInvalidAim() {
	x, y, power := int32(101), int32(50), int32(75)
	_, _, err := s.gameService.MakeShot(s.ctx, 1, models.ShotInput{
		TargetX: &x, TargetY: &y, Power: &power,
	})

	assert.ErrorIs(s.T(), err, models.ErrInvalidShot)
}

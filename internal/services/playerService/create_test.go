package playerService

import (
	"context"
	"errors"
	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/services/playerService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
	"strings"
	"testing"
)

type PlayerServiceSuite struct {
	suite.Suite
	ctx           context.Context
	playerStorage *mocks.PlayerStorage
	playerService *PlayerService
}

func (s *PlayerServiceSuite) SetupTest() {
	s.playerStorage = mocks.NewPlayerStorage(s.T())
	s.ctx = context.Background()
	s.playerService = NewPlayerService(s.playerStorage, nil, 1, 50)
}

func (s *PlayerServiceSuite) TestCreateSuccess() {
	player := &models.Player{
		Name: "Никита",
	}

	s.playerStorage.EXPECT().CreatePlayer(s.ctx, player).Return(uint64(1), nil)

	id, err := s.playerService.CreatePlayer(s.ctx, player)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), id, uint64(1))
}

func (s *PlayerServiceSuite) TestCreateStorageError() {
	player := &models.Player{
		Name: "Никита",
	}

	wantErr := errors.New("error")

	s.playerStorage.EXPECT().CreatePlayer(s.ctx, player).Return(uint64(0), wantErr)

	_, err := s.playerService.CreatePlayer(s.ctx, player)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *PlayerServiceSuite) TestCreateEmptyNameError() {
	player := &models.Player{
		Name: "",
	}

	_, err := s.playerService.CreatePlayer(s.ctx, player)

	assert.Check(s.T(), err != nil)
}

func (s *PlayerServiceSuite) TestCreateLongNameError() {
	player := &models.Player{
		Name: strings.Repeat("а", 51),
	}

	_, err := s.playerService.CreatePlayer(s.ctx, player)

	assert.Check(s.T(), err != nil)
}

func (s *PlayerServiceSuite) TestGetPlayerSuccess() {
	player := &models.Player{
		ID:   1,
		Name: "Никита",
	}

	s.playerStorage.EXPECT().GetPlayer(s.ctx, uint64(1)).Return(player, nil)

	result, err := s.playerService.GetPlayer(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), result.ID, player.ID)
	assert.Equal(s.T(), result.Name, player.Name)
}

func (s *PlayerServiceSuite) TestGetPlayerError() {
	wantErr := errors.New("player not found")

	s.playerStorage.EXPECT().GetPlayer(s.ctx, uint64(1)).Return(nil, wantErr)

	_, err := s.playerService.GetPlayer(s.ctx, 1)

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestPlayerServiceSuite(t *testing.T) {
	suite.Run(t, new(PlayerServiceSuite))
}

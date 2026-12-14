package gameService

import (
	"context"
	"errors"

	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/players_api"
	"google.golang.org/grpc"
	"gotest.tools/v3/assert"
)

type playerClientMock struct {
	players_api.PlayerServiceClient
	err      error
	playerID uint64
}

func (m *playerClientMock) GetPlayer(
	ctx context.Context,
	req *players_api.GetPlayerRequest,
	opts ...grpc.CallOption,
) (*players_api.GetPlayerResponse, error) {
	m.playerID = req.Id

	if m.err != nil {
		return nil, m.err
	}

	return &players_api.GetPlayerResponse{}, nil
}

func (s *GameServiceSuite) TestCreateGameSuccess() {
	client := &playerClientMock{}

	service := NewGameService(s.gameStorage, client)

	s.gameStorage.EXPECT().CreateGame(
		s.ctx, uint64(1),
	).Return(uint64(2), nil).Once()

	id, err := service.CreateGame(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), id, uint64(2))
	assert.Equal(s.T(), client.playerID, uint64(1))
}

func (s *GameServiceSuite) TestCreateGamePlayerError() {
	wantErr := errors.New("player not found")

	client := &playerClientMock{
		err: wantErr,
	}

	service := NewGameService(s.gameStorage, client)

	_, err := service.CreateGame(s.ctx, 1)

	assert.ErrorIs(s.T(), err, wantErr)
	assert.Equal(s.T(), client.playerID, uint64(1))
}

func (s *GameServiceSuite) TestCreateGameStorageError() {
	client := &playerClientMock{}

	service := NewGameService(s.gameStorage, client)

	wantErr := errors.New("storage error")

	s.gameStorage.EXPECT().CreateGame(
		s.ctx, uint64(1),
	).Return(uint64(0), wantErr).Once()

	_, err := service.CreateGame(s.ctx, 1)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *GameServiceSuite) TestCreateGameInvalidPlayerID() {
	_, err := s.gameService.CreateGame(s.ctx, 0)

	assert.ErrorIs(s.T(), err, models.ErrInvalidID)

	_, err = s.gameService.CreateGame(s.ctx, 2147483648)
	assert.ErrorIs(s.T(), err, models.ErrInvalidID)
}

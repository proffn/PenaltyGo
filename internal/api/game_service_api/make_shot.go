package game_service_api

import (
	"context"

	"github.com/proffn/PenaltyGo/internal/api"
	"github.com/proffn/PenaltyGo/internal/models"
	"github.com/proffn/PenaltyGo/internal/pb/games_api"
	proto_models "github.com/proffn/PenaltyGo/internal/pb/models"
)

func (s *GameServiceAPI) MakeShot(ctx context.Context, req *games_api.MakeShotRequest) (*games_api.MakeShotResponse, error) {
	if !models.ValidID(req.Id) {
		return nil, api.ToStatus(models.ErrInvalidID)
	}

	game, shot, err := s.gameService.MakeShot(ctx, req.Id, models.ShotInput{
		Direction: req.Direction,
		TargetX:   req.TargetX,
		TargetY:   req.TargetY,
		Power:     req.Power,
	})
	if err != nil {
		return nil, api.ToStatus(err)
	}

	return &games_api.MakeShotResponse{
		Game: mapGameInfo(game),
		Shot: mapShotInfo(shot),
	}, nil
}

func mapShotInfo(shot *models.Shot) *proto_models.ShotInfoModel {
	return &proto_models.ShotInfoModel{
		Id:              shot.ID,
		GameId:          shot.GameID,
		Direction:       shot.Direction,
		KeeperDirection: shot.KeeperDirection,
		IsGoal:          shot.IsGoal,
		TargetX:         shot.TargetX,
		TargetY:         shot.TargetY,
		Power:           shot.Power,
		ActualX:         shot.ActualX,
		ActualY:         shot.ActualY,
		KeeperZone:      shot.KeeperZone,
		Result:          shot.Result,
		KeeperX:         shot.KeeperX,
		KeeperY:         shot.KeeperY,
		BallSpeed:       shot.BallSpeed,
		FlightTime:      shot.FlightTime,
		Spread:          shot.Spread,
		KeeperReach:     shot.KeeperReach,
	}
}

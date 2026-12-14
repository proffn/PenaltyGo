package playerService

import (
	"strings"

	"github.com/proffn/PenaltyGo/internal/models"
)

func (s *PlayerService) validateInfo(player *models.Player) error {
	if player == nil {
		return models.ErrInvalidPlayer
	}

	player.Name = strings.TrimSpace(player.Name)
	nameLen := len([]rune(player.Name))
	if nameLen < s.minNameLen || nameLen > s.maxNameLen {
		return models.ErrInvalidName
	}

	return nil
}

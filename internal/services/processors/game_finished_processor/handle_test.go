package gamefinishedprocessor

import (
	"context"
	"errors"
	"testing"

	"github.com/proffn/PenaltyGo/internal/models"
	"gotest.tools/v3/assert"
)

type playerServiceMock struct {
	event *models.GameFinished
	err   error
}

func (m *playerServiceMock) UpdateStatistics(
	ctx context.Context,
	event *models.GameFinished,
) error {
	m.event = event

	return m.err
}

func TestHandleSuccess(t *testing.T) {
	ctx := context.Background()

	service := &playerServiceMock{}

	processor := NewGameFinishedProcessor(service)

	event := &models.GameFinished{
		GameID:   1,
		PlayerID: 1,
		Goals:    4,
	}

	err := processor.Handle(ctx, event)

	assert.NilError(t, err)
	assert.DeepEqual(t, service.event, event)
}

func TestHandleError(t *testing.T) {
	ctx := context.Background()

	wantErr := errors.New("statistics error")

	service := &playerServiceMock{
		err: wantErr,
	}

	processor := NewGameFinishedProcessor(service)

	event := &models.GameFinished{
		GameID:   1,
		PlayerID: 1,
		Goals:    3,
	}

	err := processor.Handle(ctx, event)

	assert.ErrorIs(t, err, wantErr)
}

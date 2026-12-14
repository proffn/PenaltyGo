package gameService

import (
	"math"
	"testing"

	"github.com/proffn/PenaltyGo/internal/models"
	"gotest.tools/v3/assert"
)

func TestZeroCoordinates(t *testing.T) {
	x, y, power := int32(0), int32(0), int32(1)
	shot, err := prepareShot(1, models.ShotInput{
		TargetX: &x, TargetY: &y, Power: &power,
	})

	assert.NilError(t, err)
	assert.Equal(t, shot.TargetX, int32(0))
	assert.Equal(t, shot.TargetY, int32(0))

	simulateShot(shot, 5, 0, 0)
	wantY := ballRadius / goalHeight * 100
	assert.Check(t, math.Abs(shot.ActualY-wantY) < 0.000001)
}

func TestInvalidShotInput(t *testing.T) {
	x, y, power := int32(0), int32(50), int32(50)
	input := models.ShotInput{TargetX: &x, TargetY: &y, Power: &power}

	for _, badPower := range []int32{0, 101} {
		power = badPower
		_, err := prepareShot(1, input)
		assert.ErrorIs(t, err, models.ErrInvalidShot)
	}

	power = 50
	y = -1
	_, err := prepareShot(1, input)
	assert.ErrorIs(t, err, models.ErrInvalidShot)

	y = 50
	input.Direction = "LEFT"
	_, err = prepareShot(1, input)
	assert.ErrorIs(t, err, models.ErrInvalidShot)

	input.Direction = ""
	input.TargetY = nil
	_, err = prepareShot(1, input)
	assert.ErrorIs(t, err, models.ErrInvalidShot)

	_, err = prepareShot(1, models.ShotInput{})
	assert.ErrorIs(t, err, models.ErrInvalidShot)
}

func TestOldShotFormat(t *testing.T) {
	shot, err := prepareShot(1, models.ShotInput{Direction: "LEFT"})

	assert.NilError(t, err)
	assert.Equal(t, shot.TargetX, int32(-67))
	assert.Equal(t, shot.TargetY, int32(50))
	assert.Equal(t, shot.Power, int32(50))
}

func TestKeeperSavesInCenter(t *testing.T) {
	shot := &models.Shot{TargetX: 0, TargetY: 50, Power: 60}

	simulateShot(shot, 5, 0, 0)

	assert.Equal(t, shot.Result, "SAVE")
	assert.Equal(t, shot.IsGoal, false)
}

func TestGoalWhenKeeperJumpsRight(t *testing.T) {
	shot := &models.Shot{TargetX: -70, TargetY: 50, Power: 60}
	simulateShot(shot, 6, 0, 0)

	assert.Equal(t, shot.Result, "GOAL")
	assert.Equal(t, shot.IsGoal, true)
}

func TestShotHitsPost(t *testing.T) {
	shot := &models.Shot{TargetX: 100, TargetY: 50, Power: 1}
	simulateShot(shot, 6, 0, 0)

	assert.Equal(t, shot.Result, "POST")
	assert.Equal(t, shot.IsGoal, false)
}

func TestShotHitsCrossbar(t *testing.T) {
	shot := &models.Shot{TargetX: 0, TargetY: 100, Power: 1}
	simulateShot(shot, 2, 0, 0)

	assert.Equal(t, shot.Result, "CROSSBAR")
	assert.Equal(t, shot.IsGoal, false)
}

func TestShotAboveGoal(t *testing.T) {
	shot := &models.Shot{TargetX: 0, TargetY: 100, Power: 100}
	simulateShot(shot, 2, 0.81, 0.25)

	assert.Check(t, shot.ActualY > 100)
	assert.Equal(t, shot.Result, "MISS")
	assert.Equal(t, shot.IsGoal, false)
}

func TestShotPower(t *testing.T) {
	shot := &models.Shot{TargetX: 25, TargetY: 50, Power: 20}
	simulateShot(shot, 5, 0, 0)
	assert.Equal(t, shot.Result, "SAVE")

	shot.Power = 90
	simulateShot(shot, 5, 0, 0)
	assert.Equal(t, shot.Result, "GOAL")
	assert.Equal(t, shot.BallSpeed, 120.0)
	assert.Check(t, math.Abs(shot.FlightTime-0.33) < 0.000001)
	assert.Check(t, math.Abs(shot.Spread-0.455) < 0.000001)
	assert.Check(t, math.Abs(shot.KeeperReach-0.7) < 0.000001)
}

func TestShotSpread(t *testing.T) {
	shot := &models.Shot{TargetX: 0, TargetY: 50, Power: 90}
	simulateShot(shot, 5, 0.25, 0)
	assert.Check(t, shot.ActualX > 0)

	simulateShot(shot, 5, 0.25, 0.5)
	assert.Check(t, shot.ActualX < 0)
}

func TestKeeperZones(t *testing.T) {
	sides := []string{"LEFT", "CENTER", "RIGHT"}
	for zone := int32(1); zone <= 9; zone++ {
		shot := &models.Shot{TargetY: 50, Power: 50}
		simulateShot(shot, zone, 0, 0)

		column := (zone - 1) % 3
		assert.Equal(t, shot.KeeperZone, zone)
		assert.Equal(t, shot.KeeperDirection, sides[column])
		if zone <= 3 {
			assert.Check(t, shot.KeeperY > 50)
		} else if zone <= 6 {
			assert.Check(t, math.Abs(shot.KeeperY-50) < 0.000001)
		} else {
			assert.Check(t, shot.KeeperY < 50)
		}
	}
}

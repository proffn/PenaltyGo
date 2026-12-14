package gameService

import (
	"math"
	"math/rand"

	"github.com/proffn/PenaltyGo/internal/models"
)

const (
	halfGoalWidth       = 3.66
	goalHeight          = 2.44
	ballRadius          = 0.11
	penaltySpot         = 11.0
	footReachBonus      = 0.09
	footReachHeight     = 0.55
	keeperGuessWidth    = 2.18
	keeperSpeed         = 2.62
	reactionMin         = 0.20
	reactionMax         = 0.35
	turnDelay           = 0.06
	keeperVerticalRatio = 0.83
	keeperLowReachRatio = 1.04
	middleReachBonus    = 0.16
	keeperTracking      = 0.90
	extraSpread         = 1.05
)

func prepareShot(gameID uint64, input models.ShotInput) (*models.Shot, error) {
	shot := &models.Shot{GameID: gameID}

	if input.TargetX == nil && input.TargetY == nil && input.Power == nil {
		switch input.Direction {
		case "LEFT":
			shot.TargetX = -67
		case "CENTER":
			shot.TargetX = 0
		case "RIGHT":
			shot.TargetX = 67
		case "":
			return nil, models.ErrInvalidShot
		default:
			return nil, models.ErrInvalidDirection
		}
		shot.TargetY = 50
		shot.Power = 50
	} else {
		if input.Direction != "" || input.TargetX == nil || input.TargetY == nil || input.Power == nil {
			return nil, models.ErrInvalidShot
		}
		shot.TargetX = *input.TargetX
		shot.TargetY = *input.TargetY
		shot.Power = *input.Power
	}

	if shot.TargetX < -100 || shot.TargetX > 100 || shot.TargetY < 0 || shot.TargetY > 100 ||
		shot.Power < 1 || shot.Power > 100 {
		return nil, models.ErrInvalidShot
	}

	shot.Direction = shotSide(float64(shot.TargetX))
	return shot, nil
}

func shotSide(x float64) string {
	if x < -100.0/3 {
		return "LEFT"
	}
	if x > 100.0/3 {
		return "RIGHT"
	}
	return "CENTER"
}

func calculateShot(shot *models.Shot) {
	zone := int32(rand.Intn(9) + 1)
	simulateShot(shot, zone, rand.Float64(), rand.Float64())
}

func simulateShot(shot *models.Shot, zone int32, radiusRoll, angleRoll float64) {
	power := float64(shot.Power)
	shot.BallSpeed = ballSpeed(power)
	shot.FlightTime = penaltySpot / (shot.BallSpeed / 3.6)

	p := power / 100
	overpower := math.Max(0, (power-90)/10)
	shot.Spread = 0.05 + 0.5*p*p + extraSpread*overpower*overpower
	radius := shot.Spread * math.Sqrt(radiusRoll)
	angle := 2 * math.Pi * angleRoll
	x := float64(shot.TargetX)*halfGoalWidth/100 + radius*math.Cos(angle)
	y := float64(shot.TargetY)*goalHeight/100 + radius*math.Sin(angle)
	if y < ballRadius {
		y = ballRadius
	}

	keeperX, keeperY, direction := keeperPosition(zone, x, y, shot.FlightTime, radiusRoll, angleRoll)
	shot.KeeperZone = zone
	shot.KeeperDirection = direction
	shot.KeeperReach = 1.6 - 0.01*power + middleReachBonus*math.Max(0, 1-math.Abs(power-50)/40)

	shot.ActualX = x / halfGoalWidth * 100
	shot.ActualY = y / goalHeight * 100
	shot.KeeperX = keeperX / halfGoalWidth * 100
	shot.KeeperY = keeperY / goalHeight * 100

	horizontalReach := shot.KeeperReach + ballRadius + footReachBonus*math.Max(0, 1-y/footReachHeight)
	verticalRatio := keeperVerticalRatio
	if y < keeperY {
		verticalRatio = keeperLowReachRatio
	}
	verticalReach := shot.KeeperReach*verticalRatio + ballRadius
	distance := math.Hypot((x-keeperX)/horizontalReach, (y-keeperY)/verticalReach)
	shot.Result = resolveShot(x, y, distance, 1)
	shot.IsGoal = shot.Result == "GOAL"
}

func ballSpeed(power float64) float64 {
	if power >= 50 {
		return 30 + power
	}
	p := (power - 1) / 49
	return 6 + p*(26+48*p)
}

func keeperPosition(zone int32, x, y, flightTime, radiusRoll, angleRoll float64) (float64, float64, string) {
	column := (zone - 1) % 3
	row := (zone - 1) / 3
	initialX := float64(column-1) * keeperGuessWidth
	initialY := float64(5-2*row) * goalHeight / 6
	direction := shotSide(initialX / halfGoalWidth * 100)

	phase := math.Mod(3*radiusRoll+5*angleRoll, 1)
	reaction := reactionMax - math.Sqrt(phase)*(reactionMax-reactionMin)
	if direction != shotSide(x/halfGoalWidth*100) {
		reaction += turnDelay
	}

	dx := x - initialX
	dy := y - initialY
	distance := math.Hypot(dx, dy/keeperVerticalRatio)
	availableDistance := keeperSpeed * math.Max(0, flightTime-reaction)
	if distance > 0 {
		fraction := math.Min(keeperTracking, availableDistance/distance)
		initialX += dx * fraction
		initialY += dy * fraction
	}
	return initialX, initialY, direction
}

func resolveShot(x, y, distance, reach float64) string {
	const eps = 1e-9
	side := math.Abs(x)
	if math.Hypot(side-halfGoalWidth, math.Max(0, y-goalHeight)) <= ballRadius+eps {
		return "POST"
	}
	if math.Hypot(math.Max(0, side-halfGoalWidth), y-goalHeight) <= ballRadius+eps {
		return "CROSSBAR"
	}
	if side > halfGoalWidth || y > goalHeight {
		return "MISS"
	}
	if distance <= reach+eps {
		return "SAVE"
	}
	return "GOAL"
}

package models

import "math"

func ValidID(id uint64) bool {
	return id > 0 && id <= math.MaxInt32
}

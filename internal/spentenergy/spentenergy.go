package spentenergy

import (
	"errors"
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Сообщения ошибок.
var (
	ErrInvalidArgument = errors.New("incorrect argument")
	ErrInvalidSteps    = errors.New("steps must be greater than 0")
	ErrInvalidDuration = errors.New("duration must be greater than 0")
	errInvalidHeight   = errors.New("height must be greater than 0")
	errInvalidWeight   = errors.New("weight must be greater than 0")
)

func Distance(steps int, height float64) float64 {
	if steps < 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm

	return distanceKm
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}

	durationHours := duration.Hours()
	if durationHours <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	averageSpeed := distance / durationHours

	return averageSpeed
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", ErrInvalidSteps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", errInvalidWeight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", errInvalidHeight)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", ErrInvalidDuration)
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	burnedCalories := (weight * averageSpeed * durationMin) / minInH

	return burnedCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	burnedCalories, err := RunningSpentCalories(steps, weight, height, duration)
	burnedCaloriesByWalking := burnedCalories * walkingCaloriesCoefficient

	return burnedCaloriesByWalking, err
}

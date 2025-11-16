package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("spentenergy/WalkingSpentCalories: the steps must be positive")
	}
	if weight <= 0 {
		return 0, errors.New("spentenergy/WalkingSpentCalories: the weight must be positive")
	}
	if height <= 0 {
		return 0, errors.New("spentenergy/WalkingSpentCalories: the height must be positive")
	}
	if duration <= 0 {
		return 0, errors.New("spentenergy/WalkingSpentCalories: the duration must be positive")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("spentenergy/RunningSpentCalories: the steps must be positive")
	}
	if weight <= 0 {
		return 0, errors.New("spentenergy/RunningSpentCalories: the weight must be positive")
	}
	if height <= 0 {
		return 0, errors.New("spentenergy/RunningSpentCalories: the height must be positive")
	}
	if duration <= 0 {
		return 0, errors.New("spentenergy/RunningSpentCalories: the duration must be positive")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm
}

package spentenergy

/*/
cd Dev/YaPrSprint5Final/internal/spentenergy/
go test -v ./...
/*/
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
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * speed * durationMin / minInH) * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию,
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * speed * durationMin) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 || duration <= 0 { // ошибка
		return 0
	}
	distance := Distance(steps, height) // километры
	hours := duration.Hours()
	if hours <= 0 {
		return 0 // ошибка
	}
	return distance / hours // км в час
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps < 0 || height <= 0 {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm // дист в км

}

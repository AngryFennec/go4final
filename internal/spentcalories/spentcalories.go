package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит входные данные
func parseTraining(data string) (int, string, time.Duration, error) {
	funcData := strings.Split(data, ",")
	if len(funcData) != 3 {
		return 0, "", 0, errors.New("wrong data")
	}

	steps, err := strconv.Atoi(funcData[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("zero steps")
	}

	duration, err := time.ParseDuration(funcData[2])
	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("zero duration")
	}

	return steps, funcData[1], duration, nil
}

// distance вычисляет пройденное расстояние в километрах
func distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height
	distanceValue := stepLength * float64(steps) / mInKm
	return distanceValue
}

// mainSpeed вычисляет среднюю скорость в километрах в час
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceValue := distance(steps, height)
	speed := distanceValue / duration.Hours()
	return speed
}

// TrainingInfo возвращает информацию о типе тренировки, продолжительности, дистанции, скорости и потраченных калориях
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	totalDistance := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	switch trainingType {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		err := errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		trainingType, duration.Hours(), totalDistance, speed, calories)
	return result, nil
}

// RunningSpentCalories вычисляет потраченные калории при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("zero steps")
	}
	if duration <= 0 {
		return 0, errors.New("zero duration")
	}
	if weight <= 0 {
		return 0, errors.New("zero weight")
	}
	if height <= 0 {
		return 0, errors.New("zero height")
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / float64(minInH)

	return calories, nil
}

// WalkingSpentCalories вычисляет потраченные калории при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	spentCalories := calories * walkingCaloriesCoefficient
	return spentCalories, nil
}

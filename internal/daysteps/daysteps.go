package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parseTraining парсит входные данные
func parsePackage(data string) (int, time.Duration, error) {
	funcData := strings.Split(data, ",")
	if len(funcData) != 2 {
		return 0, 0, errors.New("wrong data")
	}

	steps, err := strconv.Atoi(funcData[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, errors.New("zero steps")
	}

	duration, err := time.ParseDuration(funcData[1])
	if err != nil {
		return 0, 0, err
	}

	if duration <= 0 {
		return 0, 0, errors.New("zero duration")
	}

	return steps, duration, nil
}

// DayActionInfo возвращает информацию о количестве шагов, пройденном расстоянии и количестве потраченных калорий
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		fmt.Println("zero steps")
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	if err != nil {
		log.Println(err)
		return ""
	}

	actionInfo := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distance, calories,
	)
	return actionInfo

}

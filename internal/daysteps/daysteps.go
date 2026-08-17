package daysteps

import (
	"errors"
	"fmt"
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

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	vals := strings.Split(data, ",")
	if len(vals) != 2 {
		return 0, 0, errors.New("введено не 2 значения")
	}
	steps, err := strconv.Atoi(vals[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше нуля")
	}
	duration, err := time.ParseDuration(vals[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, errors.New("продолжительность прогулки должна быть больше нуля")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	// До этой проверки программа не дойдёт,
	// так как при steps <= 0 вернётся ошибка из parsePackage() в условии выше
	if steps <= 0 {
		return ""
	}
	distanceInM := float64(steps) * stepLength
	distanceInKm := distanceInM / float64(mInKm)
	walkingSpentCalories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil { // Эту проверку делать не просили, но я решил включить её в код
		fmt.Println(err)
		return ""
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceInKm, walkingSpentCalories)
}

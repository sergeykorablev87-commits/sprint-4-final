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
	//lenStep                    = 0.65 // средняя длина шага. Не используется. Можно удалять?
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	vals := strings.Split(data, ",")
	if len(vals) != 3 {
		return 0, "", 0, errors.New("введено не 3 значения")
	}
	steps, err := strconv.Atoi(vals[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше нуля")
	}
	duration, err := time.ParseDuration(vals[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("продолжительность активности должна быть больше нуля")
	}
	return steps, vals[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	distanceInM := float64(steps) * stepLength
	return distanceInM / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0.
	}
	distance := distance(steps, height)
	return distance / (float64(duration) / float64(time.Hour))
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, action, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)
	switch action {
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
				"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
				action, float64(duration)/float64(time.Hour), distance, meanSpeed, calories),
			nil
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
				"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
				action, float64(duration)/float64(time.Hour), distance, meanSpeed, calories),
			nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0., errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0., errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0., errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0., errors.New("продолжительность бега должна быть больше нуля")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := float64(duration) / float64(time.Minute)
	return (weight * meanSpeed * durationInMinutes) / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0., errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0., errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0., errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0., errors.New("продолжительность бега должна быть больше нуля")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := float64(duration) / float64(time.Minute)
	calories := (weight * meanSpeed * durationInMinutes) / float64(minInH)
	return calories * walkingCaloriesCoefficient, nil
}

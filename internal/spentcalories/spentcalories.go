package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining возвращает количество шагов, вид и продолжительность активности.
// Множество проверок на соответствие вводимых данных, которые были обнаружены во время тестирования.
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверное количество параметров") // Проверка на кол-во параметров (3)
	}
	stepsCheck := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsCheck)
	if stepsCheck != parts[0] {
		return 0, "", 0, fmt.Errorf("неверное количество шагов")
	}
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("неверное количество шагов")
	}
	durationCheck := strings.TrimSpace(parts[2])
	if durationCheck != parts[2] {
		return 0, "", 0, fmt.Errorf("неверная продолжительность")
	}
	duration, err := time.ParseDuration(durationCheck)
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверная продолжительность")
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("неверная продолжительность")
	}
	return steps, parts[1], duration, nil
}

// distance возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	dist := (height * stepLengthCoefficient * float64(steps)) / mInKm
	return dist
}

// meanSpeed возвращает среднюю скорость.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := (distance(steps, height)) / duration.Hours()
	return dist
}

// TrainingInfo возвращает строку с информацией о тренировке - Бег или Ходьба.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeTrng, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch typeTrng {
	case "Бег":
		runClrs, _ := RunningSpentCalories(steps, weight, height, duration)
		string1 := "Тип тренировки: " + typeTrng
		string2 := fmt.Sprintf("Длительность: %.2f ч.", duration.Hours())
		string3 := "Дистанция: " + fmt.Sprintf("%.2f", distance(steps, height)) + " км."
		string4 := "Скорость: " + fmt.Sprintf("%.2f", meanSpeed(steps, height, duration)) + " км/ч"
		string5 := "Сожгли калорий: " + fmt.Sprintf("%.2f", runClrs)
		result := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n", string1, string2, string3, string4, string5)
		return result, err
	case "Ходьба":
		walkClrs, _ := WalkingSpentCalories(steps, weight, height, duration)
		string1 := "Тип тренировки: " + typeTrng
		string2 := fmt.Sprintf("Длительность: %.2f ч.", duration.Hours())
		string3 := "Дистанция: " + fmt.Sprintf("%.2f", distance(steps, height)) + " км."
		string4 := "Скорость: " + fmt.Sprintf("%.2f", meanSpeed(steps, height, duration)) + " км/ч"
		string5 := "Сожгли калорий: " + fmt.Sprintf("%.2f", walkClrs)
		result := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n", string1, string2, string3, string4, string5)
		return result, err
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")

	}
}

// RunningSpentCalories Возвращает количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неверные параметры")
	}
	avSpeed := meanSpeed(steps, height, duration)
	runClrs := (duration.Minutes() * avSpeed * weight) / minInH
	return runClrs, nil
}

// WalkingSpentCalories - Возвращает количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	walkClrs, err := RunningSpentCalories(steps, weight, height, duration)
	walkClrs *= walkingCaloriesCoefficient
	return walkClrs, err
}

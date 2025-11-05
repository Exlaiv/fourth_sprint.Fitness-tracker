package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories" //импорт для функции WalkingSpentCalories.
) //Спасибо комьюнити Пачки за помощь с ссылкой.

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage делит входную строку на 2 части - шаги и время.
// Множество проверок на лишние символы, пустые строки и положительные параметры.
// Обновлялось во время тестов.
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверное количество параметров") // Проверка на наличие двух параметров.
	}
	stepsCheck := strings.TrimSpace(parts[0])
	if stepsCheck != parts[0] {
		return 0, 0, fmt.Errorf("неверный формат шагов")
	}
	if stepsCheck == "" || stepsCheck == "-" || stepsCheck == "+" {
		return 0, 0, fmt.Errorf("неверный формат шагов") // Отсеивание пустых или значений со знаками.
	}
	if cut, ok := strings.CutPrefix(stepsCheck, "+"); ok { // Обрезка "+".
		stepsCheck = cut
	}
	if stepsCheck == "" {
		return 0, 0, fmt.Errorf("неверный формат шагов") // Проверка на одиночный "+".
	}
	for _, char := range stepsCheck {
		if char < '0' || char > '9' { // Проверка на отсутствие лишних данных, помимо 0..9.
			return 0, 0, fmt.Errorf("неверный формат шагов")
		}
	}
	steps, err := strconv.Atoi(stepsCheck)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат шагов")
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("неверное количество шагов")
	}
	durationCheck := strings.TrimSpace(parts[1])
	if durationCheck == "" {
		return 0, 0, fmt.Errorf("пустая продолжительность")
	}
	if durationCheck != parts[1] {
		return 0, 0, fmt.Errorf("неверный формат продолжительности")
	}

	if !strings.ContainsAny(durationCheck, "hm") { // Проверка на недопустимые единицы измерения во времени.
		return 0, 0, fmt.Errorf("неверная единица измерения") // Искал функционал strings.ContainsAny - спасибо уроку по библиотекам.
	}

	for i := 0; i < len(durationCheck)-1; i++ {
		if durationCheck[i] >= '0' && durationCheck[i] <= '9' && durationCheck[i+1] == ' ' { // Проверка на пробелы между числом и единицей.
			return 0, 0, fmt.Errorf("пробел между числом и единицей")
		}
	}

	duration, err := time.ParseDuration(durationCheck)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат продолжительности")
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("неверная продолжительность")
	}

	return steps, duration, nil
}

// DayActionInfo вычисляет дистанцию в км и
// кол-во потраченных калорий.
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	distance := (float64(steps) * stepLength) / mInKm
	walkClrs, _ := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	string1 := "Количество шагов: " + fmt.Sprintf("%d", steps) + "."
	string2 := "Дистанция составила " + fmt.Sprintf("%.2f", distance) + " км."
	string3 := "Вы сожгли " + fmt.Sprintf("%.2f", walkClrs) + " ккал."
	result := fmt.Sprintf("%s\n%s\n%s\n", string1, string2, string3)
	return result
}

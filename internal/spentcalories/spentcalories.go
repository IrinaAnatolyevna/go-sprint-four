package spentcalories

import (
	"time"
        "fmt"
        "log"
        "strconv"
        "strings"

)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит строку формата "3456,Ходьба,3h00m"
func parseTraining(data string) (int, string, time.Duration, error) {
    parts := strings.Split(strings.TrimSpace(data), ",")
    if len(parts) != 3 {
        return 0, "", 0, fmt.Errorf("неверный формат данных: %s", data)
    }

    steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
    if err != nil || steps <= 0 {
        return 0, "", 0, fmt.Errorf("ошибка преобразования количества шагов: %v", err)
    }

    activity := strings.TrimSpace(parts[1])

    duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
    if err != nil || duration <= 0 {
        return 0, "", 0, fmt.Errorf("ошибка преобразования продолжительности: %v", err)
    }

    return steps, activity, duration, nil
}

// distance вычисляет дистанцию в километрах
func distance(steps int, height float64) float64 {
    // длина шага зависит от роста
    stepLen := height * stepLengthCoefficient
    // если рост не задан — используем среднюю длину шага
    if stepLen <= 0 {
        stepLen = lenStep
    }
    return (float64(steps) * stepLen) / float64(mInKm)
}

// meanSpeed вычисляет среднюю скорость (км/ч)
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
    if duration <= 0 {
        return 0
    }
    dist := distance(steps, height)
    hours := duration.Hours()
    return dist / hours
}

// RunningSpentCalories вычисляет калории при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
    if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
        return 0, fmt.Errorf("некорректные параметры для бега")
    }

    speed := meanSpeed(steps, height, duration)
    durationMinutes := duration.Minutes()
    calories := (weight * speed * durationMinutes) / minInH
    return calories, nil
}

// WalkingSpentCalories вычисляет калории при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
    if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
        return 0, fmt.Errorf("некорректные параметры для ходьбы")
    }

    speed := meanSpeed(steps, height, duration)
    durationMinutes := duration.Minutes()
    calories := (weight * speed * durationMinutes / minInH) * walkingCaloriesCoefficient
    return calories, nil
}

// TrainingInfo возвращает информацию о тренировке
func TrainingInfo(data string, weight, height float64) (string, error) {
    steps, activity, duration, err := parseTraining(data)
    if err != nil {
        log.Println(err)
        return "", err
    }

    var calories float64

    switch activity {
    case "Бег":
        calories, err = RunningSpentCalories(steps, weight, height, duration)
    case "Ходьба":
        calories, err = WalkingSpentCalories(steps, weight, height, duration)
    default:
        return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
    }

    if err != nil {
        log.Println(err)
        return "", err
    }

    dist := distance(steps, height)
    speed := meanSpeed(steps, height, duration)

    return fmt.Sprintf(
        "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
        activity, duration.Hours(), dist, speed, calories,
    ), nil
}
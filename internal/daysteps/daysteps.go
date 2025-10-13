package daysteps

import (
	"time"
        "fmt"
        "log"
        "strconv"
        "strings"
        "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage парсит строку формата "678,0h50m"
func parsePackage(data string) (int, time.Duration, error) {
    parts := strings.Split(data, ",")
    if len(parts) != 2 {
        return 0, 0, fmt.Errorf("неверный формат данных: %s", data)
  }

    steps, err := strconv.Atoi(parts[0])
    if err != nil {
        return 0, 0, fmt.Errorf("ошибка преобразования шагов: %v", err)
    }
    if steps <= 0 {
        return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
    }

    duration, err := time.ParseDuration(parts[1])
    if err != nil {
        return 0, 0, fmt.Errorf("ошибка преобразования продолжительности: %v", err)
    }
    if duration <= 0 {
        return 0, 0, fmt.Errorf("продолжительность должна быть больше 0")
    }


    return steps, duration, nil
}

// DayActionInfo возвращает строку с информацией о прогулке
func DayActionInfo(data string, weight, height float64) string {
    steps, duration, err := parsePackage(data)
    if err != nil {
        fmt.Println("Ошибка парсинга:", err)
        log.Println(err)
        return ""
    }

    if steps <= 0 {
        return ""
    }

    distanceMeters := float64(steps) * stepLength
    distanceKm := distanceMeters / mInKm

    calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
    if err != nil {
        fmt.Println("Ошибка вычисления калорий:", err)
        log.Println(err)
        return ""
    }

    return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calories)

}

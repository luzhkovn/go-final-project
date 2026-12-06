package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// NextDate вычисляет следующую дату выполнения задачи.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Проверяем правило повторения.
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("правило повторения не указано")
	}

	// Преобразуем исходную дату.
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("неверная исходная дата: %w", err)
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("неверный формат правила d")
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", fmt.Errorf("интервал должен быть от 1 до 400 дней")
		}

		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("неверный формат правила y")
		}

		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	default:
		return "", fmt.Errorf("неподдерживаемое правило повторения: %s", parts[0])
	}

	return date.Format(dateFormat), nil
}

// afterNow проверяет, что дата позже календарного дня now.
func afterNow(date time.Time, now time.Time) bool {
	today := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, time.UTC,
	)

	return date.After(today)
}

// nextDayHandler обрабатывает запросы к /api/nextdate.
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	// Если параметр now указан, используем его.
	if nowValue := r.FormValue("now"); nowValue != "" {
		var err error
		now, err = time.Parse(dateFormat, nowValue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	nextDate, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, _ = w.Write([]byte(nextDate))
}

package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("Правило повторения не может быть пустым")
	}

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", fmt.Errorf("Ошибка при парсинге даты: %w", err)
	}

	intervals := strings.Split(repeat, " ")

	switch intervals[0] {
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now.Truncate(24 * time.Hour)) {
				break
			}
		}
	case "d":
		if len(intervals) != 2 {
			return "", fmt.Errorf("Неподдерживаемый формат")
		}
		days, err := strconv.Atoi(intervals[1])
		if err != nil {
			return "", fmt.Errorf("Ошибка при конвертации в число")
		}

		if days <= 0 || days > 400 {
			return "", fmt.Errorf("Неподдерживаемый интервал дней")
		}

		for {
			date = date.AddDate(0, 0, days)
			if date.After(now.Truncate(24 * time.Hour)) {
				break
			}
		}
	default:
		return "", fmt.Errorf("Неподдерживаемый формат: %s", intervals[0])
	}

	return date.Format("20060102"), nil
}

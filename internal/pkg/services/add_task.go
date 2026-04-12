package services

import (
	"errors"
	"fmt"
	"project/internal/pkg/db"
	"strings"
	"time"
)

func CheckDate(task db.Task) (db.Task, error) {
	taskService := task
	var next string
	now := time.Now()

	if strings.TrimSpace(taskService.Title) == "" {
		return db.Task{}, errors.New("Заголовок обязательный к заполнению")
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if taskService.Date == "" {
		taskService.Date = today.Format("20060102")
	}

	t, err := time.Parse("20060102", taskService.Date)
	if err != nil {
		return db.Task{}, fmt.Errorf("Ошибка при парсинге даты: %w", err)
	}

	if t.Before(today) {
		if len(taskService.Repeat) == 0 {
			taskService.Date = today.Format("20060102")
		} else {
			next, err = NextDate(now, taskService.Date, taskService.Repeat)
			if err != nil {
				return db.Task{}, fmt.Errorf("Ошибка при вычислении даты: %w", err)
			}
			taskService.Date = next
		}
	}
	return taskService, nil
}

package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")

	if len(data) != 3 {
		return errors.New("invalid data")
	}

	steps, err := strconv.Atoi(data[0])

	if err != nil {
		return fmt.Errorf("failed to conv steps: %w", err)
	}

	if steps <= 0 {
		return errors.New("invalid steps")
	}

	duration, err := time.ParseDuration(data[2])

	if err != nil {
		return fmt.Errorf("failed to conv time: %w", err)
	}

	if duration <= 0 {
		return errors.New("invalid duration")
	}

	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			return "", fmt.Errorf("failed to calorie calculation (running): %w", err)
		}

	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			return "", fmt.Errorf("failed to calorie calculation (walking): %w", err)
		}

	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, avgSpeed, calories)

	return result, nil
}

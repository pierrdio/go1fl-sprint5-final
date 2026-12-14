package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")

	if len(data) != 2 {
		return errors.New("invalid data")
	}

	steps, err := strconv.Atoi(data[0])

	if err != nil {
		return fmt.Errorf("failed to conv steps: %w", err)
	}

	if steps <= 0 {
		return errors.New("invalid steps")
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(data[1])

	if err != nil {
		return fmt.Errorf("failed to conv time: %w", err)
	}

	if duration <= 0 {
		return errors.New("invalid duration")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 {
		return "", errors.New("invalid steps")
	}

	if ds.Duration <= 0 {
		return "", errors.New("invalid duration")
	}

	if ds.Weight <= 0 {
		return "", errors.New("invalid weight")
	}

	if ds.Height <= 0 {
		return "", errors.New("invalid height")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("failed to calorie calculation: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}

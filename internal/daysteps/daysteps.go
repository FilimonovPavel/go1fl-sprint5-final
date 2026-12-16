package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 2 {
		return fmt.Errorf("daysteps.Parse: %w", spentenergy.ErrInvalidArgument)
	}

	// Обработка шагов
	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("daysteps.Parse: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("daysteps.Parse: %w", spentenergy.ErrInvalidSteps)
	}
	ds.Steps = steps

	// Обработка продолжительности тренировки
	duration, err := time.ParseDuration(s[1])
	if err != nil {
		return fmt.Errorf("daysteps.Parse:, %w", err)
	}
	if duration.Hours() <= 0 {
		return fmt.Errorf("daysteps.Parse: %w", spentenergy.ErrInvalidDuration)
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	burnedCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("daysteps.ActionInfo: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, burnedCalories), nil
}

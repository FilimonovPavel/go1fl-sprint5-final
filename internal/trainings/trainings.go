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

// Сообщения ошибок.
var (
	ErrInvalidArgument = errors.New("incorrect argument")
	ErrInvalidSteps    = errors.New("steps must be greater than 0")
	ErrInvalidDuration = errors.New("duration must be greater than 0")
)

type Training struct {
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 3 {
		return fmt.Errorf("trainings.Parse: %w", ErrInvalidArgument)
	}

	// Обработка шагов
	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("trainings.Parse: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("trainings.Parse: %w", ErrInvalidSteps)
	}
	t.Steps = steps

	// Обработка типа тренировки
	t.TrainingType = s[1]

	// Обработка продолжительности тренировки
	duration, err := time.ParseDuration(s[2])
	if err != nil {
		return fmt.Errorf("trainings.Parse:, %w", err)
	}
	if duration.Hours() <= 0 {
		return fmt.Errorf("trainings.Parse: %w", ErrInvalidDuration)
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var burnedCalories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		burnedCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("trainings.ActionInfo: %w", err)
		}
	case "Ходьба":
		burnedCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("trainings.ActionInfo: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, burnedCalories), err
}

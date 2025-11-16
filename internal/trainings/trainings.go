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
	dataSlices := strings.Split(datastring, ",")
	if len(dataSlices) != 3 {
		return errors.New("(" + datastring + ") trainings/Parse: incorrect number of parameters")
	}
	stepsCount, err := strconv.Atoi(dataSlices[0])
	if err != nil {
		return err
	}
	if stepsCount <= 0 {
		return errors.New("(" + dataSlices[0] + ") trainings/Parse: steps count must be greater than 0")
	}
	t.Steps = stepsCount
	t.TrainingType = dataSlices[1]
	tryDuration, err := time.ParseDuration(dataSlices[2])
	if err != nil {
		return err
	}
	if tryDuration <= 0 {
		return errors.New("(" + dataSlices[2] + ") trainings/Parse: duration must be positive")
	}
	t.Duration = tryDuration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
}

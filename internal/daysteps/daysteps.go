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
	dataSlices := strings.Split(datastring, ",")
	if len(dataSlices) != 2 {
		return errors.New("(" + datastring + ") daysteps/Parse: incorrect number of parameters")
	}
	stepsCount, err := strconv.Atoi(dataSlices[0])
	if err != nil {
		return err
	}
	if stepsCount <= 0 {
		return errors.New("(" + dataSlices[0] + ") daysteps/Parse: steps count must be greater than 0")
	}
	ds.Steps = stepsCount
	tryDuration, err := time.ParseDuration(dataSlices[1])
	if err != nil {
		return err
	}
	if tryDuration <= 0 {
		return errors.New("(" + dataSlices[1] + ") daysteps/Parse: duration must be positive")
	}
	ds.Duration = tryDuration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}

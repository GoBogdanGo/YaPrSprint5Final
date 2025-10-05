package trainings

/*/
cd Dev/YaPrSprint5Final/internal/trainings/
go test -v ./...
/*/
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
	// TODO: добавить поля
	Steps                 int           // шаги
	TrainingType          string        // тип тренировки
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // структура с данными пользователя

}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	slices := strings.Split(datastring, ",")
	if len(slices) != 3 {
		return errors.New("неверный формат строки тренировки")
	}

	stepsStr := strings.TrimSpace(slices[0]) // шаги
	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return fmt.Errorf("неверное значение шагов: %s", stepsStr)
	}
	t.Steps = steps

	t.TrainingType = strings.TrimSpace(slices[1])

	durationStr := strings.TrimSpace(slices[2]) // длительность
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return fmt.Errorf("неверная длительность: %s", durationStr)
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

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

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return info, nil
}

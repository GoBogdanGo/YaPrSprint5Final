package daysteps

/*/
cd Dev/YaPrSprint5Final/internal/daysteps/
go test -v ./...
/*/
import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",") // парсим
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат строки, ожидается 'шаги,длительность'") // если неравильный формат
	}

	steps, err := strconv.Atoi(parts[0]) // парсим шаги
	if err != nil {
		return fmt.Errorf("ошибка парсинга шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше 0")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1]) // парсим время тренировки
	if err != nil {
		return fmt.Errorf("ошибка парсинга длительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("длительность должна быть больше 0")
	}
	ds.Duration = duration

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) { // выводим информацию
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)                                          //Расстояние из пакета spentenergy
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration) // Калории из пакета spentenergy
	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий: %w", err)
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return info, nil
}

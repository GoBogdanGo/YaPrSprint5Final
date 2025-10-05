package actioninfo

/*/
cd Dev/YaPrSprint5Final/internal/spentenergy/
go test -v ./...
/*/
import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		// Парсим строку
		if err := dp.Parse(data); err != nil {
			log.Printf("Ошибка при парсинге: %v\n", err)
			continue
		}

		// Получаем строку информации
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка при формировании информации: %v\n", err)
			continue
		}

		fmt.Println(info)
	}
}

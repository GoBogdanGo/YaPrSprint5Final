package personaldata

import "fmt"

type Personal struct {
	Name   string  // имя - строка
	Weight float64 // вес - КГ
	Height float64 // рост - метры
}

// вывод
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}

package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает типы, которые умеют разбирать строку с данными
// и формировать строку с информацией об активности.
// Ему соответствуют структуры trainings.Training и daysteps.DaySteps.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info разбирает каждую строку из dataset и выводит информацию об активности.
// Ошибки не останавливают программу: они записываются в лог,
// и функция переходит к следующей строке.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(info)
	}
}

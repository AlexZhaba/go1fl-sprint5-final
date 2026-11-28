package actioninfo

import (
	"fmt"
	"log"
	"strings"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info выводит сводку для каждой корректной записи.
func Info(dataset []string, dp DataParser) {
	for _, line := range dataset {
		if err := dp.Parse(line); err != nil {
			log.Printf("запись %q: %v", line, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("запись %q: %v", line, err)
			continue
		}
		fmt.Println(strings.TrimSuffix(info, "\n"))
	}
}

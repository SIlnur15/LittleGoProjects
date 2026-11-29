package main

import (
	"errors"
	"fmt"
)

var ErrOriginal = errors.New("исходная ошибка")

func doSomething() error {
	errR := ErrOriginal
	// Оборачиваем ошибку с дополнительным контекстом
	return fmt.Errorf("не удалось выполнить действие: %w", errR)
}

func main() {
	err := doSomething()
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err) // Выведет обёрнутую ошибку

		// Проверяем, содержится ли исходная ошибка в цепочке
		if errors.Is(err, ErrOriginal) {
			fmt.Println("Да, это исходная ошибка!")
		}
	}
}

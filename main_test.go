package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест на генерацию слайса с заданным размером
	size := 10
	data := generateRandomElements(size)
	if len(data) != size {
		t.Errorf("ожидаемый размер слайса: %d, получен: %d", size, len(data))
	}

	// Тест на обработку крайнего случая (размер слайса равен 0)
	emptyData := generateRandomElements(0)
	if len(emptyData) != 0 {
		t.Error("ожидал пустой слайс при размере 0")
	}
}

func TestMaximum(t *testing.T) {
	// Тест на поиск максимума в ненулевом слайсе
	data := []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}
	max := maximum(data)
	if max != 9 {
		t.Errorf("ожидали максимум 9, получили: %d", max)
	}

	// Тест на панику при пустом слайсе
	panicOccurred := false
	defer func() {
		if r := recover(); r != nil {
			panicOccurred = true
		}
	}()
	maximum([]int{})
	if !panicOccurred {
		t.Error("не произошла паника при пустом слайсе")
	}
}

func TestMaxChunks(t *testing.T) {
	// Создаём тестовый слайс с известным максимумом
	data := make([]int, 16)
	for i := range data {
		data[i] = i
	}
	data[15] = 100 // Устанавливаем известный максимум

	max := maxChunks(data)
	if max != 100 {
		t.Errorf("ожидали максимум 100, получили: %d", max)
	}
}

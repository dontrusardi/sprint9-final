package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
    //размер равен 0
    result := generateRandomElements(0)
    if len(result) != 0 {
        t.Errorf("Ожидалось пустое слайс для size=0, получено %v", result)
    }

    // отрицательный размер
    result = generateRandomElements(-5)
    if len(result) != 0 {
        t.Errorf("Ожидалось пустое слайс для отрицательного размера, получено %v", result)
    }

    // размер больше допустимого
    result = generateRandomElements(SIZE + 1)
    if len(result) != 0 {
        t.Errorf("Ожидалось пустое слайс для size > SIZE, получено %v", result)
    }

    // что размер допустимый
    size := 10
    result = generateRandomElements(size)
    if len(result) != size {
        t.Errorf("Ожидался слайс длиной %d, получен %d", size, len(result))
    }
}

func TestMaximum(t *testing.T) {
	data := []int{1, 3, 5, 2, 4}
	expected := 5
	result := maximum(data)
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}

	// тест на пустой слайс
	result = maximum([]int{})
	if result != 0 {
		t.Errorf("для пустого массива ожидается 0, получили %d", result)
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 3, 5, 2, 4, 10}
	result := maxChunks(data)
	expected := 10
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}

	// тест на 1 эл
	data = []int{7}
	result = maxChunks(data)
	expected = 7
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}
}

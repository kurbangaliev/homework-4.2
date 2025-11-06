package main

import "fmt"

// Функция, принимающая в качестве параметров два числа и ссылку на функцию
func applyOperation(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// Сложение
func addition(a, b int) int {
	return a + b
}

// Вычитание
func subtraction(a, b int) int {
	return a - b
}

// Умножение
func multiplication(a, b int) int {
	return a * b
}
func main() {
	fmt.Printf("10-2=%d\n", applyOperation(10, 2, subtraction))
	fmt.Printf("10+2=%d\n", applyOperation(10, 2, addition))
	fmt.Printf("10*2=%d\n", applyOperation(10, 2, multiplication))
}

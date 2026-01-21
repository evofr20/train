package main

import "fmt"

func worker(value int, ch chan int) {
	ch <- value * 2
}

func concurrentSum(a, b int) int {
	ch := make(chan int)

	go worker(a, ch)
	go worker(b, ch)

	return <-ch + <-ch
}

func main() {
	// Casos de prueba
	fmt.Println("Probando concurrentSum:")

	// Test 1: valores básicos
	result1 := concurrentSum(5, 3)
	fmt.Printf("concurrentSum(5, 3) = %d (esperado: 16)\n", result1)

	// Test 2: valores más grandes
	result2 := concurrentSum(10, 20)
	fmt.Printf("concurrentSum(10, 20) = %d (esperado: 60)\n", result2)

	// Test 3: valores negativos
	result3 := concurrentSum(-5, 7)
	fmt.Printf("concurrentSum(-5, 7) = %d (esperado: 4)\n", result3)

	// Test 4: valores iguales
	result4 := concurrentSum(8, 8)
	fmt.Printf("concurrentSum(8, 8) = %d (esperado: 32)\n", result4)

	fmt.Println("\nPruebas completadas!")
}

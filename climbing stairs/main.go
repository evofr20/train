package main

import "fmt"

func climbStairs(n int) int {
	if n <= 2 {
		return n
	}

	prev1, prev2 := 1, 2
	for i := 3; i <= n; i++ {
		curr := prev1 + prev2
		prev1 = prev2
		prev2 = curr
	}
	return prev2
}

func main() {
	// Casos de prueba
	testCases := []struct {
		n        int
		expected int
	}{
		{1, 1},   // 1 escalón: 1 forma
		{2, 2},   // 2 escalones: 2 formas (1+1, 2)
		{3, 3},   // 3 escalones: 3 formas (1+1+1, 1+2, 2+1)
		{4, 5},   // 4 escalones: 5 formas
		{5, 8},   // 5 escalones: 8 formas
		{6, 13},  // 6 escalones: 13 formas
		{10, 89}, // 10 escalones: 89 formas
	}

	fmt.Println("Probando climbStairs:")
	fmt.Println("====================")

	for _, tc := range testCases {
		result := climbStairs(tc.n)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("%s n=%d: resultado=%d, esperado=%d\n", status, tc.n, result, tc.expected)
	}

	// Pruebas adicionales
	fmt.Println("\nPruebas adicionales:")
	fmt.Println("===================")
	for i := 1; i <= 10; i++ {
		fmt.Printf("climbStairs(%d) = %d\n", i, climbStairs(i))
	}
}

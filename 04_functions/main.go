package main

import "fmt"

// 두 정수를 더하는 기본 함수
func add(a int, b int) int {
	return a + b
}

// 다중 반환값을 가지는 함수
func swap(a, b string) (string, string) {
	return b, a
}

func main() {
	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)

	first, second := swap("안녕", "하세요")
	fmt.Println("Swap 결과:", first, second)
}

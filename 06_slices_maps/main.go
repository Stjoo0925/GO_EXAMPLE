package main

import "fmt"

func main() {
	// 1. Slice (가변 크기 배열)
	fruits := []string{"사과", "바나나", "포도"}
	fruits = append(fruits, "오렌지") // 요소 추가

	fmt.Println("과일 리스트:", fruits)
	fmt.Println("첫 번째 과일:", fruits[0])

	// 2. Map (Key-Value 쌍)
	ranks := make(map[string]int)
	ranks["Go"] = 1
	ranks["Python"] = 2
	ranks["Java"] = 3

	fmt.Println("언어 순위:", ranks)
	fmt.Printf("Go의 순위: %d\n", ranks["Go"])

	// Map 존재 여부 확인
	val, ok := ranks["C++"]
	if !ok {
		fmt.Println("C++ 데이터가 없습니다.")
	} else {
		fmt.Println("C++ 데이터:", val)
	}
}

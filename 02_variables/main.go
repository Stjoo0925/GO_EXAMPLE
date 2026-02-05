package main

import "fmt"

func main() {
	// 1. var 키워드를 이용한 선언
	var name string = "Go 언어"
	var year int = 2009

	// 2. := (짧은 선언식, 함수 내에서만 사용 가능)
	version := 1.21

	// 3. 여러 변수 선언
	var (
		isLearning = true
		level      = "Beginner"
	)

	fmt.Printf("이름: %s\n", name)
	fmt.Printf("출시 연도: %d\n", year)
	fmt.Printf("현재 버전: %.2f\n", version)
	fmt.Printf("학습 중: %v\n", isLearning)
	fmt.Printf("난이도: %s\n", level)
}

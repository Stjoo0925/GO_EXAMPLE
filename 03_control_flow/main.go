package main

import "fmt"

func main() {
	// 1. If-Else
	score := 85
	if score >= 90 {
		fmt.Println("A 학점")
	} else if score >= 80 {
		fmt.Println("B 학점")
	} else {
		fmt.Println("C 이외")
	}

	// 2. For loop (Go에는 while이 없고 for만 있습니다)
	fmt.Print("반복문: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// 3. Switch
	os := "windows"
	switch os {
	case "windows":
		fmt.Println("윈도우 환경입니다.")
	case "darwin":
		fmt.Println("맥 환경입니다.")
	default:
		fmt.Println("기타 OS입니다.")
	}
}

package main

import "fmt"

// 구조체 정의
type Rect struct {
	width, height float64
}

// 메서드 정의 (리시버 사용)
// Rect 구조체에 면적을 구하는 기능을 추가합니다.
func (r Rect) Area() float64 {
	return r.width * r.height
}

func main() {
	// 구조체 인스턴스 생성
	r := Rect{width: 10, height: 5}

	fmt.Printf("가로: %.1f, 세로: %.1f\n", r.width, r.height)
	fmt.Printf("사각형의 면적: %.1f\n", r.Area())
}

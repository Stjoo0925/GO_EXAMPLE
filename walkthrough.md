# Go 기초 예제

Go 언어 학습을 위해 생성된 기초 예제들에 대한 상세 설명입니다.

## 1. 시작하기 (Hello World)

`01_hello/main.go` 파일에서는 Go 프로그램의 표준 구조를 볼 수 있습니다.

- `package main`: 실행 가능한 프로그램을 만들기 위한 패키지 선언입니다.
- `import "fmt"`: 표준 입출력을 위한 패키지를 불러옵니다.
- `func main()`: 프로그램의 시작점(Entry point)입니다.

## 2. 변수와 타입

`02_variables/main.go` 에서는 Go 특유의 변수 선언 방식을 다룹니다.

- `var`: 타입을 명시적으로 지정하거나 생략할 수 있습니다.
- `:=`: 'Short variable declaration'으로, 함수 내에서 타입을 추론하여 선언합니다.

## 3. 제어문

`03_control_flow/main.go` 에서는 조건과 루프를 다룹니다.

- Go에는 `while` 문이 없으며, 모든 반복은 `for` 하나로 해결합니다.
- `if` 문에서 괄호 `()`를 사용하지 않는 것이 Go의 특징입니다.

## 4. 함수

`04_functions/main.go` 에서는 Go의 강력한 기능인 다중 반환값을 확인할 수 있습니다.

- `func swap(a, b string) (string, string)` 처럼 여러 개의 값을 한 번에 반환할 수 있어 에러 처리 등에 유용합니다.

## 5. 구조체와 메서드

`05_structs_methods/main.go` 에서는 데이터와 기능을 묶는 방법을 배웁니다.

- `struct`를 통해 커스텀 타입을 정의합니다.
- 특정 타입에 종속된 함수인 '메서드'를 리시버(Receiver) 문법으로 구현합니다.

## 6. 컬렉션 (Slice & Map)

`06_slices_maps/main.go` 에서는 가장 많이 쓰이는 자료구조를 다룹니다.

- `Slice`: 동적으로 크기가 변하는 배열입니다. `append`를 사용하여 요소를 추가합니다.
- `Map`: 해시 테이블 기반의 키-값 저장소입니다.

## 다음 단계

생성된 `readme.md`를 참고하여 직접 코드를 수정하고 실행해 보며 Go의 매력을 느껴보세요!

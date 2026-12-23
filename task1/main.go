package main

import "fmt"

// Calc выполняет арифметическую операцию.
// При panic преобразует его в обычную ошибку.
func Calc(a int, op string, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("calc %d %s %d: %v", a, op, b, r)
			result = 0
		}
	}()

	switch op {
	case "+":
		result = a + b

	case "-":
		result = a - b

	case "*":
		result = a * b

	case "/":
		result = a / b

	case "%":
		result = a % b

	case "^":
		if b < 0 {
			panic("negative exponent")
		}

		result = 1
		for i := 0; i < b; i++ {
			result *= a
		}

	default:
		panic(fmt.Sprintf("unknown operator %q", op))
	}

	return
}

func main() {
	operations := []struct {
		a  int
		op string
		b  int
	}{
		{7, "+", 5},
		{7, "-", 12},
		{7, "*", 6},
		{7, "/", 2},
		{7, "/", 0},
		{7, "%", 0},
		{2, "^", 10},
		{2, "^", -1},
		{7, "?", 5},
	}

	for _, item := range operations {
		result, err := Calc(item.a, item.op, item.b)

		if err != nil {
			fmt.Printf("%d %s %d -> error: %v\n",
				item.a, item.op, item.b, err)
		} else {
			fmt.Printf("%d %s %d = %d\n",
				item.a, item.op, item.b, result)
		}
	}

	fmt.Println("calculator still running")
}

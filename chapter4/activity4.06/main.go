package main

import (
	"errors"
	"fmt"
)

func doubler(v interface{}) (string, error) {
	switch v.(type) {
	case string:
		return "string", nil
	case bool:
		return "bool", nil
	case float32, float64:
		return "float", nil
	case int, int32, int64:
		return "int", nil
	default:
		return "unknow", errors.New("unsupported type passed")
	}
}

func main() {
	res, _ := doubler(1)
	fmt.Println("1 is", res)
	res, _ = doubler("hellow")
	fmt.Println("hellow is", res)
	res, _ = doubler(true)
	fmt.Println("true is", res)
	res, _ = doubler(3.14)
	fmt.Println("3.14 is", res)
}

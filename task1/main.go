package main

import (
	"fmt"

	"github.com/RomiSE15/ap1-assignment1/task1/isbn"
)

func main() {
	numbers := []string{
		"0306406152", "0-306-40615-2", "0306406153", "123456789X",
		"123456789x", "12345X7890", "030640615",
	}
	for _, n := range numbers {
		result := "invalid"
		if isbn.Valid10(n) {
			result = "valid"
		}
		fmt.Printf("%-16s%s\n", n, result)
	}

	for _, in := range []string{"030640615", "123456789", "12345678a"} {
		if c, ok := isbn.CheckDigit(in); ok {
			fmt.Printf("check digit for %s is %c\n", in, c)
		} else {
			fmt.Printf("check digit for %s: invalid input\n", in)
		}
	}
}

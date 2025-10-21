package main


import (
	"fmt"
)


func check_num(num int, lim int, err *string) int {
	*err = ""

	for num < lim {
	
		if num < 0 { 
			num *= -1 
		} else if num % 7 == 0 {
			num *= 39 
		} else if num % 9 == 0 {
			num *= 13
			num++
			continue
		} else {
			num += 2
			num *= 3
		}

		if num % 117 == 0 {
			*err = "service error"
			break
		} else { num++ }
	}

	return num
}

func main() {
	fmt.Print("Enter an integer: ")
	
	const limit = 12307
	var n int

	_, err := fmt.Scan(&n)
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	if n >= limit {
		fmt.Print("Error: Integer limit exceeded!")
		return
	}

	var rc string
	n = check_num(n, limit, &rc)
	if rc != "" {
		fmt.Printf("%s", rc)
		return
	}

	fmt.Printf("Result: %d\n", n)
}

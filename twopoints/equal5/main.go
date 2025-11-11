package main

import "fmt"

func main() {
	sl := []int{1, 2, 3, 4, 4}
	left := 0
	right := len(sl) - 1
	for left < right {
		if sl[left]+sl[right] == 5 {
			fmt.Println("goyda!")
			left++
			right--
		} else if sl[left]+sl[right] < 5 {
			left++
		} else {
			right--
		}

	}
}

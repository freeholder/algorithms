package main

import "fmt"

func maxavsub(nums []int, k int) float64 {
	left := 0
	right := k - 1
	sum := 0
	maxAv := 0.0
	for right < len(nums) {
		window := nums[left : right+1]
		for j := 0; j < len(window); j++ {
			sum += window[j]
		}
		maxAv = max(maxAv, float64(sum)/float64(len(window)))
		sum = 0
		left++
		right++
	}
	return maxAv
}

func main() {
	fmt.Println("function is working.....")
	fmt.Println(maxavsub([]int{1, 12, -5, -6, 50, 3}, 4))
}

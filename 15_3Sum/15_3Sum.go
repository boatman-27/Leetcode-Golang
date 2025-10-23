package main

import (
	"fmt"
	"sort"
)

func sum(num1, num2, num3 int) int {
	return num1 + num2 + num3
}

func threeSum(nums []int) [][]int {
	result := make([][]int, 0)
	sort.Ints(nums)

	for current := 0; current < len(nums)-2; current++ {
		if current > 0 && nums[current] == nums[current-1] {
			continue
		}

		ele1 := current + 1
		ele2 := len(nums) - 1

		for ele1 < ele2 {
			s := sum(nums[current], nums[ele2], nums[ele1])

			if s == 0 {
				result = append(result, []int{nums[current], nums[ele1], nums[ele2]})
				ele1++
				ele2--

				for ele1 < ele2 && nums[ele1] == nums[ele1-1] {
					ele1++
				}
				for ele1 < ele2 && nums[ele2] == nums[ele2+1] {
					ele2--
				}
			} else if s < 0 {
				ele1++
			} else {
				ele2--
			}
		}

	}

	return result
}

func main() {
	nums := []int{-1, 0, 1, 2, -1, -4}

	fmt.Println(threeSum(nums))
}

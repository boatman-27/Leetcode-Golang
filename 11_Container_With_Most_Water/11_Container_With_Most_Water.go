package main

func maxArea(height []int) int {
	maxResult := 0
	left, right := 0, len(height)-1

	for left < right {
		currentArea := min(height[left], height[right]) * (right - left)

		if currentArea > maxResult {
			maxResult = currentArea
		}

		if height[left] < height[right] {
			left++
		} else {
			right--
		}

	}
	return maxResult
}

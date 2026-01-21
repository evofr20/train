package main

import "fmt"

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		if j, ok := seen[target-num]; ok {
			return []int{j, i}
		}
		seen[num] = i
	}
	return nil
}

func main() {
	// Caso de prueba 1: [2,7,11,15], target = 9
	nums1 := []int{2, 7, 11, 15}
	target1 := 9
	result1 := twoSum(nums1, target1)
	fmt.Printf("Input: nums = %v, target = %d\n", nums1, target1)
	fmt.Printf("Output: %v\n", result1)
	fmt.Printf("Verificación: nums[%d] + nums[%d] = %d + %d = %d\n\n",
		result1[0], result1[1], nums1[result1[0]], nums1[result1[1]],
		nums1[result1[0]]+nums1[result1[1]])

	// Caso de prueba 2: [3,2,4], target = 6
	nums2 := []int{3, 2, 4}
	target2 := 6
	result2 := twoSum(nums2, target2)
	fmt.Printf("Input: nums = %v, target = %d\n", nums2, target2)
	fmt.Printf("Output: %v\n", result2)
	fmt.Printf("Verificación: nums[%d] + nums[%d] = %d + %d = %d\n\n",
		result2[0], result2[1], nums2[result2[0]], nums2[result2[1]],
		nums2[result2[0]]+nums2[result2[1]])

	// Caso de prueba 3: [3,3], target = 6
	nums3 := []int{3, 3}
	target3 := 6
	result3 := twoSum(nums3, target3)
	fmt.Printf("Input: nums = %v, target = %d\n", nums3, target3)
	fmt.Printf("Output: %v\n", result3)
	if result3 != nil {
		fmt.Printf("Verificación: nums[%d] + nums[%d] = %d + %d = %d\n",
			result3[0], result3[1], nums3[result3[0]], nums3[result3[1]],
			nums3[result3[0]]+nums3[result3[1]])
	}
}

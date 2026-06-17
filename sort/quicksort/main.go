package quicksort

import "slices"

func QuickSort(array []int) []int {
	return compareElements(array)
}

func compareElements(array []int) []int {
	length := len(array)

	if length <= 1 {
		return array
	}

	pivotIndex := length - 1
	pivot := array[pivotIndex]
	left, right := []int{}, []int{}

	for _, e := range array[:pivotIndex] {
		if e < pivot {
			left = append(left, e)
			continue
		}

		right = append(right, e)
	}

	left = compareElements(left)
	left = append(left, pivot)
	right = compareElements(right)
	return slices.Concat(left, right)
}

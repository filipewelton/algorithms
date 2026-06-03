package bubblesort

import "slices"

func BubbleSort(array []int) []int {
	copy := slices.Clone(array)
	length := len(copy) - 1

	for k := length; k > 0; {
		for i, j := 0, 1; j <= length; i, j = i+1, j+1 {
			left := copy[i]
			right := copy[j]

			if left > right {
				copy[i] = right
				copy[j] = left
			}
		}

		k--
	}

	return copy
}

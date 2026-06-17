package quicksort

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuickSort(t *testing.T) {
	t.Run("when sorting an array with 4 elements", func(t *testing.T) {
		array := []int{12, 2, 8, 4}
		expectedResult := []int{2, 4, 8, 12}
		result := QuickSort(array)

		assert.Equal(t, expectedResult, result)
	})

	t.Run("when sorting an array with 2 elements", func(t *testing.T) {
		array := []int{10, -10}
		expectedResult := []int{-10, 10}
		result := QuickSort(array)

		assert.Equal(t, expectedResult, result)
	})
}

package bubblesort

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"syreclabs.com/go/faker"
)

func TestBubbleSort(t *testing.T) {
	t.Run("when sorting an array with 2 elements", func(t *testing.T) {
		array := []int{7, 5}
		expectedArray := []int{5, 7}
		result := BubbleSort(array)

		assert.Equal(t, expectedArray, result)
	})

	t.Run("when sorting an array with 4 elements", func(t *testing.T) {
		array := []int{11, 9, 7, 5}
		expectedArray := []int{5, 7, 9, 11}
		result := BubbleSort(array)

		assert.Equal(t, expectedArray, result)
	})

	t.Run("when sorting an array with 6 elements", func(t *testing.T) {
		array := []int{11, 9, 7, 5, 1, 3}
		expectedArray := []int{1, 3, 5, 7, 9, 11}
		result := BubbleSort(array)

		assert.Equal(t, expectedArray, result)
	})

	t.Run("when sorting an array with random size", func(t *testing.T) {
		array := []int{}
		size := faker.Number().Number(2)

		for range size {
			array = append(array, faker.RandomInt(0, 999))
		}

		result := BubbleSort(array)

		assert.True(t, slices.IsSorted(result))
	})
}

package binarysearch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBinarySearch(t *testing.T) {
	array := []int{1, 3, 5, 7, 9, 11, 13, 15}

	t.Run("when the number 1 is found at index 0", func(t *testing.T) {
		target := 1
		expectedIndex := 0
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 3 is found at index 1", func(t *testing.T) {
		target := 3
		expectedIndex := 1
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 5 is found at index 2", func(t *testing.T) {
		target := 5
		expectedIndex := 2
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 7 is found at index 3", func(t *testing.T) {
		target := 7
		expectedIndex := 3
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 9 is found at index 4", func(t *testing.T) {
		target := 9
		expectedIndex := 4
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 11 is found at index 5", func(t *testing.T) {
		target := 11
		expectedIndex := 5
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 13 is found at index 6", func(t *testing.T) {
		target := 13
		expectedIndex := 6
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 15 is found at index 7", func(t *testing.T) {
		target := 15
		expectedIndex := 7
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 2 is not found", func(t *testing.T) {
		target := 2
		expectedIndex := -1
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 14 is not found", func(t *testing.T) {
		target := 14
		expectedIndex := -1
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the number 16 is not found", func(t *testing.T) {
		target := 16
		expectedIndex := -1
		result := BinarySearch(array, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the array is empty", func(t *testing.T) {
		target := 0
		expectedIndex := -1
		result := BinarySearch([]int{}, target)

		assert.Equal(t, expectedIndex, result)
	})

	t.Run("when the array has one element", func(t *testing.T) {
		anotherArray := []int{1}
		target := 1
		expectedIndex := 0
		result := BinarySearch(anotherArray, target)

		assert.Equal(t, expectedIndex, result)
	})
}

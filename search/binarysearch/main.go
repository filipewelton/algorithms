package binarysearch

type offset struct {
	minIndex    int
	maxIndex    int
	centerIndex int
	length      int
}

func BinarySearch(array []int, target int) int {
	length := len(array)

	if length == 0 {
		return -1
	}

	p := offset{
		length:      length,
		minIndex:    0,
		maxIndex:    length,
		centerIndex: length / 2,
	}

	return recursiveCall(array, target, p)
}

func recursiveCall(array []int, target int, p offset) int {
	element := array[p.centerIndex]

	if target == element {
		return p.centerIndex
	} else if p.minIndex == p.centerIndex || p.centerIndex == p.maxIndex {
		return -1
	} else if target > element {
		p.minIndex = p.centerIndex
		newCenterIndex := p.centerIndex + ((p.length - p.centerIndex) / 2)
		p.centerIndex = newCenterIndex
	} else if target < element {
		p.maxIndex = p.centerIndex
		p.centerIndex = p.centerIndex - (p.centerIndex / 2)

		if p.centerIndex == p.maxIndex {
			p.centerIndex = 0
		}
	}

	return recursiveCall(array, target, p)
}

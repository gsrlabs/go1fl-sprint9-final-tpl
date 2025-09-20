package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {

	testCases := []struct {
		actualSize   int
		expectedSize int
	}{
		{
			actualSize:   -10,
			expectedSize: 0,
		},
		{
			actualSize:   0,
			expectedSize: 0,
		},
		{
			actualSize:   100,
			expectedSize: 100,
		},
	}

	for _, ts := range testCases {
		data := generateRandomElements(ts.actualSize)
		assert.Len(t, data, ts.expectedSize)
	}

	data := generateRandomElements(1000000)

	for _, v := range data {
		assert.Greater(t, v, 0)
	}

}

func TestMaximumAndMaxChunks(t *testing.T) {

	testCases := []struct {
		actualData      []int
		expectedMaximum int
	}{
		{
			actualData:      []int{10, 2, 3, 100, 5, 6, 7, 1, 9, 20, 54, 11, 22, 33, 18},
			expectedMaximum: 100,
		},
		{
			actualData:      []int{5, 25, 15, 20, 10, 1},
			expectedMaximum: 25,
		},
		{
			actualData:      []int{10},
			expectedMaximum: 10,
		},
		{
			actualData:      []int{},
			expectedMaximum: -1,
		},
	}

	for _, ts := range testCases {
		maximum := maximum(ts.actualData)
		assert.EqualValues(t, ts.expectedMaximum, maximum)

		maxChunks := maxChunks(ts.actualData)
		assert.EqualValues(t, ts.expectedMaximum, maxChunks)

	}
}

func TestMaximumVsMaxChunks(t *testing.T) {
    data := generateRandomElements(100999)
    maximum := maximum(data)
    maxChunks := maxChunks(data)
    assert.EqualValues(t, maximum, maxChunks)
}

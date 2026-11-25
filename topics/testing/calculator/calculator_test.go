package calculator_test

import (
	"golang/topics/testing/calculator"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd(t *testing.T) {
	actual := calculator.Add(2, 3)
	expected := 5
	assert.Equal(t, expected, actual)
	assert.NotEqual(t, 6, actual)
}
func TestAddition(t *testing.T) {
	testcase := []struct {
		input  [2]int
		output int
	}{
		{[2]int{2, 3}, 5},
		{[2]int{2, 13}, 15},
	}
	for _, tc := range testcase {
		actual := calculator.Add(tc.input[0], tc.input[1])
		assert.Equal(t, tc.output, actual)
	}
}

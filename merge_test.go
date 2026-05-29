package intervals

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMergeNil(t *testing.T) {
	actual := Merge[int](nil)
	assert.Nil(t, actual)
}

func TestMergeZero(t *testing.T) {
	actual := Merge[int]([]Interval[int]{})
	assert.Nil(t, actual)
}

func TestMergeSingle(t *testing.T) {
	intervals := []Interval[int]{
		{Begin: 0, End: 10},
	}
	actual := Merge[int](intervals)
	assert.Equal(t, intervals, actual)
}

func TestMergeTwoNotIntersecting(t *testing.T) {
	intervals := []Interval[int]{
		{Begin: 10, End: 10},
		{Begin: 0, End: 5},
	}
	actual := Merge[int](intervals)
	assert.Equal(t, []Interval[int]{
		{Begin: 0, End: 5},
		{Begin: 10, End: 10},
	}, actual)
}

func TestMergeTwoIntersecting(t *testing.T) {
	intervals := []Interval[int]{
		{Begin: 0, End: 10},
		{Begin: -5, End: 5},
	}
	actual := Merge[int](intervals)
	assert.Equal(t, []Interval[int]{
		{Begin: -5, End: 10},
	}, actual)
}

func TestMergeTwoIncluding(t *testing.T) {
	intervals := []Interval[int]{
		{Begin: 0, End: 10},
		{Begin: 2, End: 5},
	}
	actual := Merge[int](intervals)
	assert.Equal(t, []Interval[int]{
		{Begin: 0, End: 10},
	}, actual)
}

func TestMergeMultiple(t *testing.T) {
	intervals := []Interval[int]{
		{Begin: 33, End: 35},
		{Begin: 10, End: 15},
		{Begin: 24, End: 25},
		{Begin: 20, End: 22},
		{Begin: 31, End: 32},
		{Begin: 25, End: 30},
		{Begin: 19, End: 26},
		{Begin: 0, End: 10},
	}
	actual := Merge[int](intervals)
	assert.Equal(t, []Interval[int]{
		{Begin: 0, End: 15},
		{Begin: 19, End: 30},
		{Begin: 31, End: 32},
		{Begin: 33, End: 35},
	}, actual)
}

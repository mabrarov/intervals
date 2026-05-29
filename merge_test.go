package intervals

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMergeNil(t *testing.T) {
	actual := Merge[int](nil)
	require.Nil(t, actual)
}

func TestMergeZero(t *testing.T) {
	actual := Merge[int]([]Interval[int]{})
	require.Nil(t, actual)
}

func TestMergeSingle(t *testing.T) {
	intervals := []Interval[int]{
		{Start: 0, End: 10},
	}
	actual := Merge[int](intervals)
	require.Equal(t, intervals, actual)
}

func TestMergeTwoNotIntersecting(t *testing.T) {
	intervals := []Interval[int]{
		{Start: 10, End: 10},
		{Start: 0, End: 5},
	}
	actual := Merge[int](intervals)
	require.Equal(t, []Interval[int]{
		{Start: 0, End: 5},
		{Start: 10, End: 10},
	}, actual)
}

func TestMergeTwoIntersecting(t *testing.T) {
	intervals := []Interval[int]{
		{Start: 0, End: 10},
		{Start: -5, End: 5},
	}
	actual := Merge[int](intervals)
	require.Equal(t, []Interval[int]{
		{Start: -5, End: 10},
	}, actual)
}

func TestMergeTwoIncluding(t *testing.T) {
	intervals := []Interval[int]{
		{Start: 0, End: 10},
		{Start: 2, End: 5},
	}
	actual := Merge[int](intervals)
	require.Equal(t, []Interval[int]{
		{Start: 0, End: 10},
	}, actual)
}

func TestMergeMultiple(t *testing.T) {
	intervals := []Interval[int]{
		{Start: 33, End: 35},
		{Start: 10, End: 15},
		{Start: 24, End: 25},
		{Start: 20, End: 22},
		{Start: 31, End: 32},
		{Start: 25, End: 30},
		{Start: 19, End: 26},
		{Start: 0, End: 10},
	}
	actual := Merge[int](intervals)
	require.Equal(t, []Interval[int]{
		{Start: 0, End: 15},
		{Start: 19, End: 30},
		{Start: 31, End: 32},
		{Start: 33, End: 35},
	}, actual)
}

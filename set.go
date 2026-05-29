package intervals

import (
	"cmp"
	"slices"
)

type Set[T cmp.Ordered] struct {
	minPoint  T
	maxPoint  T
	intervals []Interval[T]
}

func NewSet[T cmp.Ordered](intervals []Interval[T]) Set[T] {
	intervals = Merge(intervals)
	if len(intervals) == 0 {
		return Set[T]{
			intervals: intervals,
		}
	}
	return Set[T]{
		minPoint:  intervals[0].Start,
		maxPoint:  intervals[len(intervals)-1].End,
		intervals: intervals,
	}
}

func (s Set[T]) Includes(point T) bool {
	if len(s.intervals) == 0 {
		return false
	}
	if point < s.minPoint || point > s.maxPoint {
		return false
	}
	if point == s.minPoint || point == s.maxPoint {
		return true
	}
	_, found := slices.BinarySearchFunc(s.intervals, point, func(interval Interval[T], point T) int {
		if point < interval.Start {
			return 1
		}
		if interval.End < point {
			return -1
		}
		return 0
	})
	return found
}

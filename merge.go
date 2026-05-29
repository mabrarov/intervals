package intervals

import (
	"cmp"
	"slices"
)

func Merge[T cmp.Ordered](intervals []Interval[T]) []Interval[T] {
	if len(intervals) == 0 {
		return nil
	}

	intervals = slices.Clone(intervals)
	if len(intervals) == 1 {
		return intervals
	}

	slices.SortFunc(intervals, func(a, b Interval[T]) int {
		return cmp.Compare(a.Start, b.Start)
	})

	last := 0
	for _, interval := range intervals[1:] {
		if intervals[last].End < interval.Start {
			last++
			intervals[last] = interval
			continue
		}
		if intervals[last].End < interval.End {
			intervals[last].End = interval.End
		}
	}
	return intervals[:last+1]
}

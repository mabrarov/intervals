package intervals

import "cmp"

type Interval[T cmp.Ordered] struct {
	Start, End T
}

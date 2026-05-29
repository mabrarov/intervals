package intervals

import "cmp"

type Interval[T cmp.Ordered] struct {
	Begin, End T
}

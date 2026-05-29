# Algorithm checking if point belongs to intervals

Algorithm to check if a single-dimension point belongs to a set of intervals.

Usage:

```go
package main

import (
	"fmt"

	"github.com/mabrarov/intervals"
)

func main() {
	s := intervals.NewSet([]intervals.Interval[int]{
		{Begin: 33, End: 35},
		{Begin: 10, End: 15},
		{Begin: 24, End: 25},
		{Begin: 20, End: 22},
		{Begin: 31, End: 32},
		{Begin: 25, End: 30},
		{Begin: 19, End: 26},
		{Begin: 0, End: 10},
	})

	for i := range 38 {
		if s.Includes(i) {
			fmt.Printf("Includes %d\n", i)
		} else {
			fmt.Printf("Does not include %d\n", i)
		}
	}
}
```

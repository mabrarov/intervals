package intervals

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNilSet(t *testing.T) {
	s := NewSet[int](nil)
	assert.False(t, s.Includes(1))
}

func TestEmptySet(t *testing.T) {
	s := NewSet([]Interval[int]{})
	assert.False(t, s.Includes(1))
}

func TestSingleSet(t *testing.T) {
	s := NewSet([]Interval[int]{
		{Start: 10, End: 20},
	})
	assert.False(t, s.Includes(9))
	assert.True(t, s.Includes(10))
	assert.True(t, s.Includes(15))
	assert.True(t, s.Includes(20))
	assert.False(t, s.Includes(25))
}

func TestMultipleSet(t *testing.T) {
	s := NewSet([]Interval[int]{
		{Start: 33, End: 35},
		{Start: 10, End: 15},
		{Start: 24, End: 25},
		{Start: 20, End: 22},
		{Start: 31, End: 32},
		{Start: 25, End: 30},
		{Start: 19, End: 26},
		{Start: 0, End: 10},
	})
	assert.False(t, s.Includes(-5))
	assert.True(t, s.Includes(0))
	assert.True(t, s.Includes(1))
	assert.True(t, s.Includes(15))
	assert.False(t, s.Includes(16))
	assert.True(t, s.Includes(19))
	assert.True(t, s.Includes(20))
	assert.True(t, s.Includes(30))
	assert.True(t, s.Includes(31))
	assert.True(t, s.Includes(32))
	assert.True(t, s.Includes(33))
	assert.True(t, s.Includes(34))
	assert.True(t, s.Includes(35))
	assert.False(t, s.Includes(36))
}

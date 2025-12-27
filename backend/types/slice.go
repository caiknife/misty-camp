package types

import (
	"math/rand/v2"
	"slices"
	"sort"

	"github.com/samber/lo"
	"github.com/samber/lo/mutable"
	"github.com/samber/lo/parallel"

	"misty/backend/fjson"
)

func init() {
}

var (
	_ RedisValue    = Slice[int](nil)
	_ DatabaseValue = Slice[int](nil)
	_ ISlice[int]   = Slice[int](nil)
)

type Slice[T comparable] []T

func (s Slice[T]) String() string {
	toString, err := fjson.MarshalToString(s)
	if err != nil {
		return ""
	}
	return toString
}

func (s Slice[T]) MarshalText() (string, error) {
	return fjson.MarshalToString(s)
}

func (s Slice[T]) UnmarshalText(str string) error {
	return fjson.UnmarshalFromString(str, &s)
}

func (s Slice[T]) UnmarshalBinary(data []byte) error {
	return fjson.Unmarshal(data, &s)
}

func (s Slice[T]) MarshalBinary() (data []byte, err error) {
	return fjson.Marshal(s)
}

func (s Slice[T]) Len() int {
	return len(s)
}

func (s Slice[T]) Contain(v T) bool {
	return lo.Contains(s, v)
}

func (s Slice[T]) IsEmpty() bool {
	return s.Len() == 0
}

func (s Slice[T]) Count(v T) int {
	return lo.Count(s, v)
}

func (s Slice[T]) Random() T {
	var v T
	if s.IsEmpty() {
		return v
	}
	idx := rand.IntN(s.Len())
	return s[idx]
}

func (s Slice[T]) ForEach(f func(T, int)) {
	lo.ForEach(s, f)
}

func (s Slice[T]) ParallelForEach(f func(T, int)) {
	parallel.ForEach(s, f)
}

func (s Slice[T]) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

// Sort
//
//	@Description:	切片排序
//	@receiver		s
//	@param			less
func (s Slice[T]) Sort(less func(i, j int) bool) {
	sort.SliceStable(s, less)
}

// Clone
//
//	@Description:	返回切片的副本
//	@receiver		s
//	@return			Slice[T]
func (s Slice[T]) Clone() Slice[T] {
	return slices.Clone(s)
}

func (s Slice[T]) Shuffle() {
	mutable.Shuffle(s)
}

func (s Slice[T]) First() T {
	if s.IsEmpty() {
		var v T
		return v
	}
	return s[0]
}

func (s Slice[T]) Last() T {
	if s.IsEmpty() {
		var v T
		return v
	}
	return s[s.Len()-1]
}

func (s Slice[T]) Find(f func(T) bool) (T, bool) {
	return lo.Find(s, f)
}

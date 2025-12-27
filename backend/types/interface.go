package types

import "encoding"

type BizCode interface {
	Code() int
	Msg() string
}

// RedisValue
//
//	@Description:	凡是存储在redis中的结构体，都需要实现这个接口
type RedisValue interface {
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

type TextValue interface {
	encoding.TextMarshaler
	encoding.TextUnmarshaler
}

type DatabaseValue interface {
	MarshalText() (string, error)
	UnmarshalText(string) error
}

type ISlice[T comparable] interface {
	Len() int
	IsEmpty() bool
	Count(v T) int
	Contain(v T) bool
	Random() T
	Shuffle()
	Find(f func(T) bool) (T, bool)
	ForEach(f func(T, int))
	ParallelForEach(f func(T, int))
	First() T
	Last() T
}

type IMap[K comparable, V any] interface {
	HasKey(K) bool
	Get(key K) (V, bool)
	Set(k K, v V)
	ForEach(func(K, V))
	ParallelForEach(func(K, V))
	Keys() []K
	Values() []V
	Len() int
	IsEmpty() bool
}

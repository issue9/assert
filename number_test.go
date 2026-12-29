// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package assert

import (
	"math"
	"testing"
	"time"
)

func TestAssertion_Length_NotLength(t *testing.T) {
	a := New(t, false)

	a.Length(nil, 0)
	a.Length([]int{1, 2}, 2)
	a.Length([3]int{1, 2, 3}, 3)
	a.NotLength([3]int{1, 2, 3}, 2)
	a.Length(map[string]string{"1": "1", "2": "2"}, 2)
	a.NotLength(map[string]string{"1": "1", "2": "2"}, 3)
	slices := []rune{'a', 'b', 'c'}
	ps := &slices
	pps := &ps
	a.Length(pps, 3)
	a.NotLength(pps, 2)
	a.Length("string", 6)
	a.NotLength("string", 4)
}

func TestAssertion_Greater_Less(t *testing.T) {
	a := New(t, false)

	a.Greater[uint16](5, 3).Less(uint8(5), 6).GreaterEqual[uint64](5, 5).LessEqual[uint](5, 5)
}

func TestAssertion_Positive_Negative(t *testing.T) {
	a := New(t, false)

	a.Positive[float32](5).Negative[float64](-5)
}

func TestAssertion_Between(t *testing.T) {
	a := New(t, false)

	a.Between[int8](5, 1, 6).
		BetweenEqual[int16](5, 5, 6).
		BetweenEqual[int32](6, 5, 6).
		BetweenEqualMin[int64](5, 5, 6).
		BetweenEqualMax[uint32](5, 4, 5)
}

func TestAssertion_InDetla(t *testing.T) {
	a := New(t, false)

	a.InDelta(10, 10.5, 0.5)
	a.InDelta(time.Duration(10), time.Duration(11), 5)
	a.InDelta(10, 10.5, 0.50001)
	a.NotInDelta(10, 10.5, 0.49)

	a.NotInDelta(math.Inf(1), 1, 0.5)

	// 差值按 float64 计算，落在 [-delta, delta] 范围内即通过
	a.InDelta(0.1+0.2, 0.3, 1e-15)
	a.InDelta(float64(1<<53), float64(1<<53)+1024, 1024)
	a.InDelta(5, 5, math.Inf(1))

	a.Panic(func() { a.InDelta(5, 5, -1) }, "delta=%v 非法时应 panic", -1)
	a.Panic(func() { a.NotInDelta(5, 5, math.NaN()) }, "delta=%v 非法时应 panic", math.NaN())
}

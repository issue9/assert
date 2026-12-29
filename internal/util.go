// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package internal 公用函数
package internal

import (
	"reflect"
	"strings"
	"unicode/utf8"
)

// 判断一个值是否为空(0, "", false, 空数组等)。
// []string{""}空数组里套一个空字符串，不会被判断为空。
func IsEmpty(expr any) bool {
	if IsZero(expr) {
		return true
	}

	rv := reflect.ValueOf(expr)
	for rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Chan: // 长度为 0 的数组也是 empty
		return rv.Len() == 0
	default:
		return false
	}
}

func IsZero(v any) bool {
	if IsNil(v) || reflect.ValueOf(v).IsZero() {
		return true
	}

	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	return rv.IsZero()
}

// IsNil 判断一个值是否为 nil。
// 当特定类型的变量，已经声明，但还未赋值时，也将返回 true
func IsNil(expr any) bool {
	if nil == expr {
		return true
	}

	v := reflect.ValueOf(expr)
	k := v.Kind()

	return k >= reflect.Chan && k <= reflect.Slice && v.IsNil()
}

// 判断两个值是否相等
//
// 除了通过 [reflect.DeepEqual] 判断值是否相等之外，一些类似
// 可转换的数值也能正确判断，比如以下值也将会被判断为相等：
//
//	int8(5)                     == int(5)
//	[]int{1,2}                  == []int8{1,2}
//	[]int{1,2}                  == [2]int8{1,2}
//	[]int{1,2}                  == []float32{1,2}
//	map[string]int{"1":1,"2":2}   == map[string]int8{"1":1,"2":2}
//
//	// map 的键值不同，即使可相互转换也判断不相等。
//	map[int]int{1:1,2:2}        != map[int8]int{1:1,2:2}
func IsEqual(v1, v2 any) bool {
	if reflect.DeepEqual(v1, v2) {
		return true
	}

	vv1 := reflect.ValueOf(v1)
	vv2 := reflect.ValueOf(v2)

	if !vv1.IsValid() || !vv2.IsValid() {
		return vv1.IsValid() == vv2.IsValid()
	}

	if vv1 == vv2 {
		return true
	}

	vv1Type := vv1.Type()
	vv2Type := vv2.Type()

	// Comparable() 判断的是运行时可比较性，接口字段中可能含有切片等不可比较的动态值。
	if vv1.Comparable() && vv2.Comparable() && v1 == v2 {
		return true
	}

	// 过滤掉已经在 reflect.DeepEqual() 进行处理的类型
	switch vv1Type.Kind() {
	case reflect.Struct, reflect.Pointer, reflect.Func, reflect.Interface:
		return false
	case reflect.Slice, reflect.Array:
		// vv2.Kind() 与 vv1 的不相同
		if vv2.Kind() != reflect.Slice && vv2.Kind() != reflect.Array {
			// 虽然类型不同，但可以相互转换成 vv1 的，如：vv2 是 string，vv1 是 []byte，
			if isByteOrRuneSlice(vv1Type) && vv2Type.ConvertibleTo(vv1Type) {
				return IsEqual(vv1.Interface(), vv2.Convert(vv1Type).Interface())
			}
			return false
		}

		// reflect.DeepEqual() 未考虑类型不同但是类型可转换的情况，比如：
		// []int{8,9} == []int8{8,9}，此处重新对 slice 和 array 做比较处理。
		if vv1.Len() != vv2.Len() {
			return false
		}

		for i := 0; i < vv1.Len(); i++ {
			if !IsEqual(vv1.Index(i).Interface(), vv2.Index(i).Interface()) {
				return false
			}
		}
		return true // for 中所有的值比较都相等，返回 true
	case reflect.Map:
		if vv2.Kind() != reflect.Map {
			return false
		}

		if vv1.IsNil() != vv2.IsNil() {
			return false
		}
		if vv1.Len() != vv2.Len() {
			return false
		}
		if vv1.Pointer() == vv2.Pointer() {
			return true
		}

		// 两个 map 的键名类型不同
		if vv2Type.Key() != vv1Type.Key() {
			return false
		}

		for _, index := range vv1.MapKeys() {
			vv2Index := vv2.MapIndex(index)
			if !vv2Index.IsValid() {
				return false
			}

			if !IsEqual(vv1.MapIndex(index).Interface(), vv2Index.Interface()) {
				return false
			}
		}
		return true // for 中所有的值比较都相等，返回 true
	case reflect.String:
		if vv2.Kind() == reflect.String {
			return vv1.String() == vv2.String()
		}
		// 仅允许 byte/rune 序列转换为 string，避免 Go 允许整数转 string，导致 IsEqual("A", 65) 之类的误判。
		if isByteOrRuneSlice(vv2Type) && vv2Type.ConvertibleTo(vv1Type) {
			return IsEqual(vv1.Interface(), vv2.Convert(vv1Type).Interface())
		}

		return false
	}

	if vv1Type.ConvertibleTo(vv2Type) && vv2Type.ConvertibleTo(vv1Type) {
		return vv2.Interface() == vv1.Convert(vv2Type).Interface() &&
			vv1.Interface() == vv2.Convert(vv1Type).Interface()
	}

	return false
}

// IsContains 判断 container 是否包含了 item 的内容。若是指针，会判断指针指向的内容
func IsContains(container, item any) bool {
	if container == nil || item == nil { // nil不包含任何东西
		return false
	}

	if IsEqual(container, item) {
		return true
	}

	cv := reflect.ValueOf(container)
	iv := reflect.ValueOf(item)

	for cv.Kind() == reflect.Pointer {
		cv = cv.Elem()
	}

	for iv.Kind() == reflect.Pointer {
		iv = iv.Elem()
	}

	if !cv.IsValid() || !iv.IsValid() { // 类型化 nil 指针
		return false
	}

	// 判断是字符串的情况，按 Kind 而非类型断言，以支持命名类型。
	if c, ok := stringValue(cv, false); ok {
		i, ok := stringValue(iv, true)
		if !ok {
			return false
		}
		return strings.Contains(c, i)
	}

	if (cv.Kind() == reflect.Slice) || (cv.Kind() == reflect.Array) {
		if !cv.IsValid() || cv.Len() == 0 { // 空的，就不算包含另一个，即使另一个也是空值。
			return false
		}

		if !iv.IsValid() {
			return false
		}

		// item 是 container 的一个元素
		for i := 0; i < cv.Len(); i++ {
			if IsEqual(cv.Index(i).Interface(), iv.Interface()) {
				return true
			}
		}

		// 开始判断 item 的元素是否与 container 中的元素相等。

		// 若 item 的长度为 0，表示不包含
		if (iv.Kind() != reflect.Slice) || (iv.Len() == 0) {
			return false
		}

		// item 的元素比 container 的元素多
		if iv.Len() > cv.Len() {
			return false
		}

		// 依次比较 item 的各个子元素是否都存在于 container
	LOOP:
		for i := 0; i < cv.Len(); i++ {
			if i+iv.Len() > cv.Len() { // cv 剩余的元素已经没有 iv 多了
				return false
			}

			for j := 0; j < iv.Len(); j++ {
				if !IsEqual(cv.Index(i+j).Interface(), iv.Index(j).Interface()) {
					continue LOOP
				}
			}
			return true
		}
		return false
	} // end cv.Kind == reflect.Slice and reflect.Array

	if cv.Kind() == reflect.Map {
		if cv.Len() == 0 {
			return false
		}

		if (iv.Kind() != reflect.Map) || (iv.Len() == 0) {
			return false
		}

		if iv.Len() > cv.Len() {
			return false
		}

		// MapIndex 要求 key 的类型可赋值给 container 的键类型。
		if cv.Type().Key() != iv.Type().Key() {
			return false
		}

		// 判断所有 item 的项都存在于 container 中
		for _, key := range iv.MapKeys() {
			cvItem := cv.MapIndex(key)
			if !cvItem.IsValid() { // container 中不包含该值。
				return false
			}
			ivItem := iv.MapIndex(key)
			if !ivItem.IsValid() {
				return false
			}

			if !IsEqual(cvItem.Interface(), ivItem.Interface()) {
				return false
			}
		}
		// for 中的所有判断都成立，返回 true
		return true
	}

	return false
}

// isByteOrRuneSlice 判断 t 是否为元素类型为 byte(uint8) 或 rune(int32) 的切片或数组
func isByteOrRuneSlice(t reflect.Type) bool {
	if t.Kind() != reflect.Slice && t.Kind() != reflect.Array {
		return false
	}
	switch t.Elem().Kind() {
	case reflect.Uint8, reflect.Int32:
		return true
	default:
		return false
	}
}

// stringValue 将字符串、byte/rune 序列以及可选的单个 byte/rune 转换成字符串。
// 按 Kind 判断而非类型断言，以支持命名类型。
func stringValue(v reflect.Value, allowScalar bool) (string, bool) {
	if !v.IsValid() {
		return "", false
	}

	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Slice:
		switch v.Type().Elem().Kind() {
		case reflect.Uint8:
			bs := make([]byte, v.Len())
			for i := range bs {
				bs[i] = byte(v.Index(i).Uint())
			}
			return string(bs), true
		case reflect.Int32:
			rs := make([]rune, v.Len())
			for i := range rs {
				r := rune(v.Index(i).Int())
				if !utf8.ValidRune(r) {
					return "", false
				}
				rs[i] = r
			}
			return string(rs), true
		}
	case reflect.Uint8:
		if allowScalar {
			return string([]byte{byte(v.Uint())}), true
		}
	case reflect.Int32:
		if allowScalar {
			r := rune(v.Int())
			if !utf8.ValidRune(r) {
				return "", false
			}
			return string(r), true
		}
	}
	return "", false
}

// GetType 获取 v1 和 v2 的类型，若值为 nil，则返回 nil 类型
func GetType(ptr bool, v1, v2 any) (t1, t2 reflect.Type) {
	t1 = reflect.TypeOf(v1)
	t2 = reflect.TypeOf(v2)

	if ptr {
		for t1 != nil && t1.Kind() == reflect.Pointer {
			t1 = t1.Elem()
		}
		for t2 != nil && t2.Kind() == reflect.Pointer {
			t2 = t2.Elem()
		}
	}

	return
}

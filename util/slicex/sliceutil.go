package slicex

import "reflect"

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// ChunkSlice 把slice分割为新的数组块
func ChunkSlice[T any](slice []T, size int) [][]T {
	var chunks [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}

// InSlice 判断value是否在slice中
func InSlice[T comparable](value T, slices []T) bool {
	for _, v := range slices {
		if value == v {
			return true
		}
	}
	return false
}

func Contains[T any](origin []T, element T) bool {
	for _, v := range origin {
		if reflect.DeepEqual(v, element) {
			return true
		}
	}
	return false
}

// IsSlice 判断指定值i是否是slice类型
func IsSlice(slice any) bool {
	return reflect.ValueOf(slice).Kind() == reflect.Slice
}

// UniqueSlice 移除slice中重复的值
func UniqueSlice[T comparable](slice []T) []T {
	if len(slice) == 0 {
		return slice
	}
	m := make(map[T]bool)
	var result []T
	for _, v := range slice {
		if !m[v] {
			m[v] = true
			result = append(result, v)
		}
	}
	return result
}

// SumSlice 对slice中的元素求和
func SumSlice[T Numeric](slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
}

// MergeSlice 将多个slice合并成一个slice
func MergeSlice[T any](slices ...[]T) []T {
	var newSlice []T
	for _, slice := range slices {
		for _, v := range slice {
			newSlice = append(newSlice, v)
		}
	}
	return newSlice
}

// ColumnSlice 获取slice中某个单一列的值
func ColumnSlice[T any](slice []T, column string) []any {
	// 获取切片的反射值
	sliceValue := reflect.ValueOf(slice)

	// 获取切片的长度和元素类型
	length := sliceValue.Len()
	elementType := sliceValue.Type().Elem()

	// 获取指定字段的反射值
	fieldIndex := -1
	for i := 0; i < elementType.NumField(); i++ {
		field := elementType.Field(i)
		if field.Name == column {
			fieldIndex = i
			break
		}
	}
	if fieldIndex == -1 {
		return []any{}
	}

	// 构造返回值切片
	result := make([]any, length)

	// 获取每个元素指定字段的值，并添加到返回值切片中
	for i := 0; i < length; i++ {
		elementValue := sliceValue.Index(i)
		fieldValue := elementValue.Field(fieldIndex)
		result[i] = fieldValue.Interface()
	}

	return result
}

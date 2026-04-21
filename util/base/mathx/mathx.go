package mathx

import (
	"math"
	"math/rand"
	"time"
)

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Max 返回slice中最大值
func Max[T Numeric](slice []T) T {
	if len(slice) == 0 {
		return 0
	}
	max := slice[0]
	for _, value := range slice {
		if value > max {
			max = value
		}
	}
	return max
}

// Min 返回slice中最小值
func Min[T Numeric](slice []T) T {
	if len(slice) == 0 {
		return 0
	}
	min := slice[0]
	for _, value := range slice {
		if value < min {
			min = value
		}
	}
	return min
}

// Abs 返回一个数的绝对值
func Abs[T Numeric](num T) T {
	return T(math.Abs(float64(num)))
}

// Ceil 对float数据向上取整
func Ceil[T float32 | float64](num T) int {
	return int(math.Ceil(float64(num)))
}

// Floor 对float数据向下取整
func Floor[T float32 | float64](num T) int {
	return int(math.Floor(float64(num)))
}

// Rand 生成随机整数
func Rand[T Numeric](min, max T) T {
	rand.Seed(time.Now().UnixNano())
	return T(rand.Intn(int(max)-int(min)+1) + int(min))
}

// Round 对float数据四舍五入
func Round[T float32 | float64](num T) int {
	return int(math.Round(float64(num)))
}

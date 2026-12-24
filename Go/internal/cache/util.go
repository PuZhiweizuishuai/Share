package cache

import "time"

// nowMillis 当前时间毫秒时间戳
func nowMillis() int64 {
	return time.Now().UnixMilli()
}

// intPtr 返回 int 指针（用于模型中的可空整型字段）
func intPtr(v int) *int {
	return &v
}

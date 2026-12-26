package controller

import "strconv"

// atoiDefault 解析查询参数，失败返回默认值（空→默认，对齐 Spring 行为）
func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
package utils

import (
	"errors"
	"strings"
)

// Check 检查一个字符串
func Check(text string) error {
	if Filter == nil {
		return errors.New("过滤器没有初始化")
	}

	words := Filter.FindAll(text)
	if len(words) == 0 {
		return nil
	}

	return errors.New("包含敏感词：" + strings.Join(words, "、"))
}

// CheckMulti 检查多个字符串
func CheckMulti(texts ...string) error {
	for _, text := range texts {
		if err := Check(text); err != nil {
			return err
		}
	}
	return nil
}

// Has 是否包含敏感词
func Has(text string) bool {
	if Filter == nil {
		return false
	}

	return len(Filter.FindAll(text)) > 0
}

// Replace 替换敏感词
func Replace(text string) string {
	if Filter == nil {
		return text
	}

	return Filter.Replace(text, '*')
}

// FindAll 返回所有命中的敏感词
func FindAll(text string) []string {
	if Filter == nil {
		return nil
	}

	return Filter.FindAll(text)
}

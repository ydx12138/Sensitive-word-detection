package utils

import (
	"fmt"

	"github.com/importcjj/sensitive"
)

var Filter *sensitive.Filter

// Init 初始化敏感词库
func Init(dictPath string) error {
	Filter = sensitive.New()

	if err := Filter.LoadWordDict(dictPath); err != nil {
		return fmt.Errorf("加载敏感词词典失败: %w", err)
	}
	return nil
}

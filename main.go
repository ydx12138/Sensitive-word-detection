package main

import (
	"demo1/internal/uitls"
	"fmt"
)

func main() {

	if err := utils.Init("D:\\go代码\\yancaozhi\\internal\\敏感词文件.txt"); err != nil {
		panic(err)
	}
	err := utils.Replace("你好，非法集资哈哈哈赌博")
	fmt.Println(err)
}

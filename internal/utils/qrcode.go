package utils

import (
	"fmt"
	"log"

	"github.com/skip2/go-qrcode"
)

func PrintQRCode(url string) {
	// qrcode.Medium 是容错率
	// 256 是大小，但终端打印通常用不到这个 size，主要是生成对象
	qr, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		log.Fatal(err)
	}

	// 直接输出字符画到终端
	// true 表示反色（有些终端背景黑，有些背景白，可能需要调整）
	fmt.Println(qr.ToSmallString(false))
}

package main

import _ "embed"

// iphoneIconPNG 手机端剪切板读写通知使用的 iPhone 图标。
// 图标随二进制打包，启动时写入 exe 同目录的 iphone.png，保证单文件分发也能显示图标。
//
//go:embed iphone.png
var iphoneIconPNG []byte
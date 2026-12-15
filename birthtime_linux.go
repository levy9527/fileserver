//go:build !darwin && !windows

package main

import (
	"os"
	"time"
)

// birthTime 在无法直接取得创建时间的平台上退回修改时间。
func birthTime(info os.FileInfo) time.Time {
	return info.ModTime()
}

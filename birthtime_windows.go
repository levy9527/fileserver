//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
)

// birthTime 返回文件创建时间，取不到时退回修改时间。
func birthTime(info os.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, st.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}

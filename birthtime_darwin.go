//go:build darwin

package main

import (
	"os"
	"syscall"
	"time"
)

// birthTime 返回文件创建时间，取不到时退回修改时间。
func birthTime(info os.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(st.Birthtimespec.Sec, st.Birthtimespec.Nsec)
	}
	return info.ModTime()
}

//go:build linux || darwin

package judge

import (
	"os"
	"syscall"
)

// procCPUSeconds 返回进程累计 CPU 时间（秒）
func procCPUSeconds() float64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

// procMaxRSSKB 返回已结束进程的峰值内存（KB）
func procMaxRSSKB(st *os.ProcessState) int {
	if st == nil {
		return 0
	}
	if ru, ok := st.SysUsage().(*syscall.Rusage); ok && ru != nil {
		return int(ru.Maxrss)
	}
	return 0
}

//go:build !linux && !darwin

package judge

import "os"

// procCPUSeconds Windows 上不采样进程 CPU，返回 0（页面显示 0%）
func procCPUSeconds() float64 { return 0 }

// procMaxRSSKB Windows 上拿不到峰值内存，返回 0
func procMaxRSSKB(st *os.ProcessState) int { return 0 }

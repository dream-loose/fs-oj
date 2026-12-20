package judge

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

/* ============ 老编译器兼容头 ============

问题：MinGW-w64 GCC 8.1 的 <filesystem> 有 bug。只要代码写了
#include <bits/stdc++.h>（几乎所有竞赛代码都这么写），连同 <filesystem>
一起进来，就会在 fs_path.h 里报

    error: no match for 'operator!=' (operand types are
    'std::filesystem::__cxx11::path' and 'std::filesystem::__cxx11::path')

这不是选手的错，是 8.1 自身的头文件顺序 bug（8.2 才修）。

解决：编译器主版本 < 9 时，在编译目录下塞一份自己的 bits/stdc++.h
（不放 <filesystem>、<execution> 这类会炸的头），再用 -I 把它放在
系统 include 之前。选手源码一个字都不用改。
========================================== */

const shimStdCXX = `// FS OJ 兼容头（替代 <bits/stdc++.h>）
// 老版 MinGW（GCC 8.x）自带的 <filesystem> 编译不过，所以这里不包含它。
#ifndef FS_OJ_COMPAT_STDCXX_H
#define FS_OJ_COMPAT_STDCXX_H
#define __FS_OJ_COMPAT_STDCXX__ 1

#include <cassert>
#include <cctype>
#include <cerrno>
#include <cfenv>
#include <cfloat>
#include <cinttypes>
#include <climits>
#include <clocale>
#include <cmath>
#include <csetjmp>
#include <csignal>
#include <cstdarg>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>
#include <cwchar>
#include <cwctype>

#include <algorithm>
#include <bitset>
#include <chrono>
#include <complex>
#include <deque>
#include <exception>
#include <fstream>
#include <functional>
#include <iomanip>
#include <ios>
#include <iosfwd>
#include <iostream>
#include <istream>
#include <iterator>
#include <limits>
#include <list>
#include <locale>
#include <map>
#include <memory>
#include <mutex>
#include <new>
#include <numeric>
#include <ostream>
#include <queue>
#include <random>
#include <ratio>
#include <regex>
#include <set>
#include <sstream>
#include <stack>
#include <stdexcept>
#include <streambuf>
#include <string>
#include <system_error>
#include <thread>
#include <tuple>
#include <typeindex>
#include <typeinfo>
#include <type_traits>
#include <unordered_map>
#include <unordered_set>
#include <utility>
#include <valarray>
#include <vector>

// C++17 里 GCC 8 已经能用的部分（不含 <filesystem> / <execution>）
#include <any>
#include <optional>
#include <string_view>
#include <variant>

#endif
`

// 源码自己要用文件系统的，就别塞兼容头了——让它直接面对真实 <filesystem>
var seriousFSHeaders = regexp.MustCompile(`#\s*include\s*[<"](filesystem|experimental/filesystem|execution)[>"]`)

var (
	verOnce  sync.Once
	majorVer int // 0 表示没探测出来
)

// compilerMajor 探测 g++ 主版本号（-dumpversion 输出 8.1.0 之类）
func (n *NativeClient) compilerMajor() int {
	verOnce.Do(func() {
		if v := strings.TrimSpace(os.Getenv("OJ_ASSUME_GCC_MAJOR")); v != "" {
			if m, err := strconv.Atoi(v); err == nil && m > 0 {
				majorVer = m
				return
			}
		}
		out, err := exec.Command(n.compiler, "-dumpversion").Output()
		if err != nil {
			majorVer = 0
			return
		}
		s := strings.TrimSpace(string(out))
		m := 0
		for _, ch := range s {
			if ch >= '0' && ch <= '9' {
				m = m*10 + int(ch-'0')
			} else {
				break
			}
		}
		majorVer = m
	})
	return majorVer
}

// shimInclude 决定是否启用兼容头，返回要给 g++ 加的 -I 目录（空表示不启用）
func (n *NativeClient) shimInclude(buildDir, code string) string {
	if seriousFSHeaders.MatchString(code) {
		return ""
	}
	major := n.compilerMajor()
	forced := os.Getenv("OJ_SHIM_HEADER") == "1"
	if major == 0 && !forced {
		return ""
	}
	if major >= 9 && !forced {
		return ""
	}
	dir := filepath.Join(buildDir, "_inc", "bits")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(dir, "stdc++.h"), []byte(shimStdCXX), 0o644); err != nil {
		return ""
	}
	return filepath.Join(buildDir, "_inc")
}

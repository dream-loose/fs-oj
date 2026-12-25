// Package anticheat 做代码查重：先把源码压成「骨架」，再用 k-gram 指纹算相似度。
//
// 思路（自用规模，够用且不依赖外部服务）：
//  1. 归一化：去掉注释与字符串内容，压缩空白 —— 挡住「改注释、改缩进、改输出文案」这种小动作；
//  2. 分词：标识符 / 数字 / 符号各算一个 token；
//  3. 指纹：对 token 序列取长度 k 的滑动窗口，每个窗口算一个 64 位哈希，取集合；
//  4. 相似度：两个集合的 Jaccard（交集 / 并集）。
//
// 同时算两遍：保留原始标识符（抓「直接抄」）和把自定义标识符按出现顺序换成 v1/v2（抓「只改了变量名」）。
// 最终取两者较大值，并按差值给出判定类型。
package anticheat

import (
	"fmt"
	"sort"
	"strings"
)

// K 是 k-gram 的窗口长度。取 6：太短会把常见写法（for i 循环）算成相似，太长则小改动就逃掉。
const K = 6

// 相似度阈值判定
const (
	KindIdentical = "identical" // 几乎一字不差
	KindRenamed   = "renamed"   // 骨架一样，只换了标识符
	KindSimilar   = "similar"   // 大段相同
)

// cppKeywords 只用于「标识符归一化」时区分：关键字保留原样，自定义名字才换 vN。
var cppKeywords = map[string]bool{
	"int": true, "long": true, "short": true, "char": true, "bool": true, "float": true, "double": true,
	"void": true, "unsigned": true, "signed": true, "const": true, "static": true, "inline": true,
	"struct": true, "class": true, "public": true, "private": true, "protected": true, "virtual": true,
	"namespace": true, "using": true, "std": true, "template": true, "typename": true, "typedef": true,
	"if": true, "else": true, "for": true, "while": true, "do": true, "switch": true, "case": true,
	"default": true, "break": true, "continue": true, "return": true, "goto": true, "sizeof": true,
	"new": true, "delete": true, "true": true, "false": true, "nullptr": true, "NULL": true,
	"main": true, "cin": true, "cout": true, "endl": true, "printf": true, "scanf": true,
	"vector": true, "string": true, "map": true, "set": true, "pair": true, "queue": true, "stack": true,
	"include": true, "define": true, "iostream": true, "bits": true, "stdc": true, "h": true,
}

// Strip 去掉注释、把字符串/字符字面量的内容抹成下划线，其余原样保留。
func Strip(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	rs := []rune(src)
	n := len(rs)
	for i := 0; i < n; {
		c := rs[i]
		switch {
		case c == '/' && i+1 < n && rs[i+1] == '/':
			for i < n && rs[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && rs[i+1] == '*':
			i += 2
			for i+1 < n && !(rs[i] == '*' && rs[i+1] == '/') {
				i++
			}
			i += 2
			if i > n {
				i = n
			}
			b.WriteRune('\n')
		case c == '"' || c == '\'':
			quote := c
			b.WriteRune(quote)
			i++
			for i < n && rs[i] != quote {
				if rs[i] == '\\' && i+1 < n {
					i++
				}
				i++
			}
			b.WriteRune('_')
			if i < n {
				b.WriteRune(quote)
				i++
			}
		default:
			b.WriteRune(c)
			i++
		}
	}
	return b.String()
}

// stripPreproc 丢掉 #include / #define / #pragma 这类预处理行。
// 这行内容人人一样（#include <bits/stdc++.h> 一行就能贡献一堆公共 k-gram），
// 不剔掉会让所有人之间的相似度一起虚高，查重的意义就没了。
func stripPreproc(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t\r"), "#") {
			b.WriteByte('\n')
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// Tokens 分词：连续 [A-Za-z0-9_] 算一个 token，其它非空白字符各自成 token。
func Tokens(src string) []string {
	s := stripPreproc(Strip(src))
	out := make([]string, 0, len(s)/3+8)
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, c := range s {
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			flush()
		case c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'):
			cur.WriteRune(c)
		default:
			flush()
			out = append(out, string(c))
		}
	}
	flush()
	return out
}

// Rename 把自定义标识符按首次出现顺序统一成 v1, v2 …；关键字、标准库名、数字保留。
// 这样 a[i] = a[j] 和 x[p] = x[q] 会变成同一串，能抓住「只改变量名」的抄法。
func Rename(tokens []string) []string {
	seen := map[string]string{}
	out := make([]string, len(tokens))
	next := 0
	for i, t := range tokens {
		if t == "" || !isIdent(t) || cppKeywords[t] {
			out[i] = t
			continue
		}
		if alias, ok := seen[t]; ok {
			out[i] = alias
			continue
		}
		next++
		alias := "v" + itoa(next)
		seen[t] = alias
		out[i] = alias
	}
	return out
}

func isIdent(t string) bool {
	c := t[0]
	if c >= '0' && c <= '9' {
		return false
	}
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func itoa(n int) string { return fmt.Sprint(n) }

// fingerprints 取 k-gram 哈希集合
func fingerprints(tokens []string) map[uint64]struct{} {
	out := map[uint64]struct{}{}
	if len(tokens) < K {
		// 太短的代码直接整串当一个指纹，避免永远 0 相似度
		if len(tokens) > 0 {
			out[hashTokens(tokens)] = struct{}{}
		}
		return out
	}
	for i := 0; i+K <= len(tokens); i++ {
		out[hashTokens(tokens[i:i+K])] = struct{}{}
	}
	return out
}

func hashTokens(ts []string) uint64 {
	const (
		offset64 = 1469598103934665603
		prime64  = 1099511628211
	)
	var h uint64 = offset64
	for _, t := range ts {
		for i := 0; i < len(t); i++ {
			h ^= uint64(t[i])
			h *= prime64
		}
		h ^= 0xff // token 分隔，避免 "ab"+"c" 与 "a"+"bc" 撞在一起
		h *= prime64
	}
	return h
}

func jaccard(a, b map[uint64]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// Fingerprint 是提前算好的、可复用的提交指纹，避免两两比较时重复分词。
type Fingerprint struct {
	Raw     map[uint64]struct{} // 原始标识符
	Renamed map[uint64]struct{} // 标识符归一化之后
	Tokens  int                 // 原始 token 数，用于过滤「太短没意义」的提交
}

// Build 预先处理一段源码
func Build(src string) *Fingerprint {
	ts := Tokens(src)
	return &Fingerprint{
		Raw:     fingerprints(ts),
		Renamed: fingerprints(Rename(ts)),
		Tokens:  len(ts),
	}
}

// Compare 返回相似度（0~1）、判定类型、共同指纹数
func Compare(a, b *Fingerprint) (float64, string, int) {
	raw := jaccard(a.Raw, b.Raw)
	ren := jaccard(a.Renamed, b.Renamed)

	score, kind := raw, KindSimilar
	if ren > score {
		score = ren
	}
	switch {
	case raw >= 0.97:
		// 连标识符都一样，直接抄
		kind = KindIdentical
	case ren >= 0.85 && ren > raw:
		// 骨架一样但名字不一样 → 改了变量名 / 重刷了注释空行
		kind = KindRenamed
	default:
		kind = KindSimilar
	}

	shared := 0
	for k := range a.Renamed {
		if _, ok := b.Renamed[k]; ok {
			shared++
		}
	}
	return score, kind, shared
}

// Similarity 一步到位：给两段源码，返回相似度与判定类型（测试与临时排查用）
func Similarity(a, b string) (float64, string) {
	s, k, _ := Compare(Build(a), Build(b))
	return s, k
}

// TopShared 列出两段代码共同的最长若干片段（按 token 还原成可读文本），给后台展示「像在哪」。
func TopShared(a, b string, limit int) []string {
	ta, tb := Tokens(a), Tokens(b)
	// 用 Rename 之后的序列找公共片段，这样改名也认得出
	ra, rb := Rename(ta), Rename(tb)

	type hit struct {
		startA int
		length int
	}
	hits := make([]hit, 0, 8)
	i := 0
	for i < len(ra) {
		bestLen := 0
		for j := 0; j < len(rb); j++ {
			k := 0
			for i+k < len(ra) && j+k < len(rb) && ra[i+k] == rb[j+k] {
				k++
			}
			if k > bestLen {
				bestLen = k
			}
		}
		if bestLen >= 8 { // 太短的公共片段没意义
			hits = append(hits, hit{startA: i, length: bestLen})
			i += bestLen
		} else {
			i++
		}
	}
	sort.Slice(hits, func(x, y int) bool { return hits[x].length > hits[y].length })
	out := make([]string, 0, limit)
	for _, h := range hits {
		if len(out) >= limit {
			break
		}
		end := h.startA + h.length
		if end > len(ta) {
			end = len(ta)
		}
		// 用原始 token 还原（保留当事人自己的名字），超过 200 个 token 截断
		seg := ta[h.startA:end]
		if len(seg) > 200 {
			seg = seg[:200]
		}
		out = append(out, joinCode(seg))
	}
	return out
}

// joinCode 把 token 拼回一行，只在「词 词」之间和少量位置留空格，尽量接近人写的代码
func joinCode(ts []string) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 && needSpace(ts[i-1], t) {
			b.WriteByte(' ')
		}
		b.WriteString(t)
	}
	return b.String()
}

func isWordish(t string) bool {
	if t == "" {
		return false
	}
	c := t[0]
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func needSpace(prev, cur string) bool {
	if isWordish(prev) && isWordish(cur) {
		return true
	}
	switch prev {
	case ";", ",", ")", "}", "{", ":":
		return true
	}
	if cur == "{" {
		return true
	}
	return false
}

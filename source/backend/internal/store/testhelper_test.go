package store

import (
	"path/filepath"

	"fs-oj/backend/internal/config"
)

// testConfig 给测试用的最小配置：不读环境变量、不碰真实目录
func testConfig() *config.Config {
	return &config.Config{
		DBPath:        filepath.Join("testdata", "unused.db"),
		JWTSecret:     "test-secret",
		JudgeMode:     "client",
		CPPCompiler:   "g++",
		MaxCodeBytes:  64000,
		CompileTimeMs: 10000,
		Workers:       1,
		UploadDir:     "testdata/uploads",
	}
}

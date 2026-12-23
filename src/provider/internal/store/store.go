// Package store 是元云数据的持久化：整份读、整份写。
//
// 两个驱动：file 给本地开发与测试（Path 是本地目录，Key 是目录下的文件名），
// oss 给生产（Path 是桶名，Key 是对象键）。对象存储会失联，「读不到」不能伪装成
// 「空」：Load 的错误一律上抛，由调用方决定是否让进程起不来。
package store

import "fmt"

// Config 是持久化配置：Driver 选驱动，Path 的含义随驱动变。
type Config struct {
	Driver string // file / oss，空值按 file
	Path   string // file: 本地目录；oss: 桶名
	Key    string // file: 目录下的文件名；oss: 对象键
}

// Store 是单对象存储：整份数据读成一个对象，写时整对象覆盖。
//
// Load 返回 (nil, false, nil) 表示对象不存在（空存储起步）；
// 其余错误（鉴权、网络、桶不存在、本地读失败）一律返回 error。
type Store interface {
	Load() (data []byte, found bool, err error)
	Save(data []byte) error
}

// New 按驱动分发；Driver 为空时用 file。
func New(cfg Config) (Store, error) {
	driver := cfg.Driver
	if driver == "" {
		driver = "file"
	}
	switch driver {
	case "file":
		return newFileStore(cfg.Path, cfg.Key)
	case "oss":
		return newOSSStore(cfg.Path, cfg.Key)
	default:
		return nil, fmt.Errorf("未知的 store 驱动：%s（可选 file / oss）", driver)
	}
}

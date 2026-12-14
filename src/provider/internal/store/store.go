// Package store 提供数据持久化抽象层。
//
// 支持两种驱动:
//   - "file": 本地 JSON 文件存储（开发环境）
//   - "oss":  阿里云对象存储（生产环境）
//
// 门户数据（内容、工作区记录等）都走这一层：数据落持久层，不硬编码进二进制，
// 改数据不发版、不重启。
//
// 使用方式:
//
//	s, err := store.New(store.Config{
//	    Driver: "file",
//	    Path:   "data",
//	})
package store

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNotFound 表示集合里没有这条记录。
//
// 读不到（驱动失联、权限）与读到空（键不存在）必须分开：调用方拿它判断
// “还没写过”，其余错误一律上报，不冒充不存在。
var ErrNotFound = errors.New("store: not found")

// Store 是数据存储的统一接口。
type Store interface {
	// List 列出集合中的所有记录。
	List(collection string) ([]byte, error)

	// Get 获取集合中指定 ID 的记录。
	Get(collection, id string) ([]byte, error)

	// Create 在集合中创建新记录，返回分配的 ID。
	Create(collection string, data []byte) (id string, err error)

	// Update 更新集合中指定 ID 的记录。
	Update(collection, id string, data []byte) error

	// Put 按指定 ID 写入记录，不存在则建。内容数据（content/recipes）这类
	// 有固定键的记录用它落库，不靠随机 ID。
	Put(collection, id string, data []byte) error

	// Delete 删除集合中指定 ID 的记录。
	Delete(collection, id string) error

	// Close 释放存储资源。
	Close() error
}

// Config 是存储驱动的配置。
type Config struct {
	// Driver 指定存储驱动: "file" 或 "oss"
	Driver string `json:"driver"`

	// Path 是数据存储路径:
	//   - file 驱动: 本地目录路径
	//   - oss 驱动:  bucket 名称
	Path string `json:"path"`

	// 以下几项只在 oss 驱动下使用。
	Endpoint        string `json:"endpoint,omitempty"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	AccessKeySecret string `json:"access_key_secret,omitempty"`
}

// New 根据配置创建对应的 Store 实现。
func New(cfg Config) (Store, error) {
	switch strings.ToLower(cfg.Driver) {
	case "file", "":
		return newFileStore(cfg.Path)
	case "oss":
		return newOSSStore(cfg)
	default:
		return nil, fmt.Errorf("unknown store driver: %q", cfg.Driver)
	}
}

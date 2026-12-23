package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// defaultKey 是 Key 缺省时的对象名。
const defaultKey = "meta.json"

// fileStore 把整份数据写成目录下的一个本地 JSON 文件。
//
// 只给本地开发与测试用：生产走 oss 驱动，容器里只有 /tmp 可写，
// 落本地文件等于实例回收即丢。
type fileStore struct {
	path string
}

func newFileStore(dir, key string) (*fileStore, error) {
	if dir == "" {
		return nil, errors.New("file 驱动缺本地目录路径（QTCLOUD_META_STORE_PATH）")
	}
	if key == "" {
		key = defaultKey
	}
	return &fileStore{path: filepath.Join(dir, filepath.FromSlash(key))}, nil
}

// Load 读整份数据；文件不存在当空存储起步，其余错误一律上报。
func (s *fileStore) Load() ([]byte, bool, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("读 %s 失败：%w", s.path, err)
	}
	return raw, true, nil
}

// Save 整份覆盖：先写同目录临时文件再改名，不落半截文件。
func (s *fileStore) Save(data []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("建目录失败：%w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("写 %s 失败：%w", tmp, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("落盘 %s 失败：%w", s.path, err)
	}
	return nil
}

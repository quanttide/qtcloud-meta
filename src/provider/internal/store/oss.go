package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
)

// ossStore 把整份数据写成对象存储里的一个对象，写时整对象覆盖。
//
// 判存在直接 GET，不用 HEAD：HEAD 只回状态码，404 分不出 NoSuchKey
// （对象没有，当空存储起步）与 NoSuchBucket（桶没有，是错误）。
type ossStore struct {
	bucket *oss.Bucket
	key    string
}

// newOSSStore 建对象存储驱动。桶名与凭证缺一项都直接报错，进程起不来，
// 不给空默认、不静默降级到 file。
func newOSSStore(bucketName, key string) (*ossStore, error) {
	if bucketName == "" {
		return nil, errors.New("oss 驱动缺桶名（QTCLOUD_META_STORE_PATH）")
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if cfg.OSSEndpoint == "" || cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" {
		return nil, errors.New("oss 驱动缺连接信息" +
			"（QTCLOUD_OSS_ENDPOINT / QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET），拒绝启动")
	}
	if key == "" {
		key = defaultKey
	}
	client, err := oss.New(cfg.OSSEndpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("初始化 OSS 客户端失败：%w", err)
	}
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("打开 OSS 桶 %s 失败：%w", bucketName, err)
	}
	return &ossStore{bucket: bucket, key: key}, nil
}

// Load 读整份数据：对象不存在当空存储起步，其余错误（鉴权、网络、桶不存在）上报。
func (s *ossStore) Load() ([]byte, bool, error) {
	body, err := s.bucket.GetObject(s.key)
	if err == nil {
		defer body.Close()
		raw, err := io.ReadAll(body)
		if err != nil {
			return nil, false, fmt.Errorf("读取对象 %s 失败：%w", s.key, err)
		}
		return raw, true, nil
	}
	var svcErr oss.ServiceError
	if errors.As(err, &svcErr) && svcErr.StatusCode == http.StatusNotFound && svcErr.Code == "NoSuchKey" {
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("读取对象 %s 失败：%w", s.key, err)
}

// Save 整对象覆盖写。
func (s *ossStore) Save(data []byte) error {
	if err := s.bucket.PutObject(s.key, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("写入对象 %s 失败：%w", s.key, err)
	}
	return nil
}

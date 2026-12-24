// Package config 三段式配置：默认值 → CONFIG_PATH JSON → 环境变量逐项覆盖。
//
// 顺序固定，任何一段不合法都直接启动失败，不带病跑。环境变量前缀
// QTCLOUD_META_；OSS 凭证沿用组织统一前缀 QTCLOUD_OSS_（与 qtcloud-data /
// qtcloud-media 同名，一套密钥跨服务）。变量表见 src/provider/README.md。
//
// 持久化三段语义：STORE_DRIVER 选驱动，STORE_PATH 的含义随驱动变——
// file 是本地目录，oss 是桶名；STORE_KEY 是对象名（file 是目录下的文件名）。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// Config 是 provider 的全部可配项。
type Config struct {
	// Addr 监听地址，形如 ":8080"
	Addr string `json:"addr"`

	// APIBaseURL API 网关基址，派生身份云：<base>/qtcloud-auth。
	// 身份判定不本地化，身份云地址从这里推，不另立一项配置。
	APIBaseURL string `json:"api_base_url"`

	// 持久化：file（本地开发与测试）或 oss（生产）
	StoreDriver string `json:"store_driver"`
	StorePath   string `json:"store_path"`
	StoreKey    string `json:"store_key"`

	// CategoriesKey 是标准范畴对象的键，与主数据共用同一驱动与路径
	CategoriesKey string `json:"categories_key"`

	// 主数据 + 本体 MVP 的前缀（统一走三段式，环境变量前缀 QTCLOUD_META_）；
	// 对象键按领域隔离、域内按实体的 ontology slug 分片，域段拼在配置前缀之前：
	// {domain}/ontology/{slug}.yaml、{domain}/golden/{slug}/、
	// {domain}/counter/{slug}_seq.txt（不写死域名）。
	OntologyPrefix   string `json:"ontology_prefix"`
	GoldenPrefix     string `json:"golden_prefix"`
	MappingPrefix    string `json:"mapping_prefix"`
	CounterPrefix    string `json:"counter_prefix"`
	InboxPrefix      string `json:"inbox_prefix"`
	QuarantinePrefix string `json:"quarantine_prefix"`

	// 对象存储连接信息（仅 oss 驱动需要，缺了启动失败）
	OSSEndpoint        string `json:"oss_endpoint"`
	OSSAccessKeyID     string `json:"oss_access_key_id"`
	OSSAccessKeySecret string `json:"oss_access_key_secret"`

	// 日志
	LogLevel  string `json:"log_level"`
	LogFormat string `json:"log_format"`
}

// Defaults 不读环境的默认值，测试与构建用。
func Defaults() *Config {
	return &Config{
		Addr:             ":8080",
		APIBaseURL:       "https://api.quanttide.com",
		StoreDriver:      "file",
		StorePath:        "data",
		StoreKey:         "meta.json",
		CategoriesKey:    "categories.json",
		OntologyPrefix:   "ontology/",
		GoldenPrefix:     "golden/",
		MappingPrefix:    "mapping/",
		CounterPrefix:    "counter/",
		InboxPrefix:      "inbox/",
		QuarantinePrefix: "quarantine/",
		OSSEndpoint:      "oss-cn-hangzhou.aliyuncs.com",
		LogLevel:         "info",
		LogFormat:        "text",
	}
}

// Load 读配置：默认值 → CONFIG_PATH JSON → 环境变量，再校验。
func Load() (*Config, error) {
	cfg := Defaults()
	if path := strings.TrimSpace(os.Getenv("CONFIG_PATH")); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取 CONFIG_PATH 失败：%w", err)
		}
		if err := json.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("解析 CONFIG_PATH 失败：%w", err)
		}
	}
	overlayEnv(cfg)
	return cfg, cfg.Validate()
}

// overlayEnv 环境变量逐项覆盖：只覆盖非空值，空值不抹默认。
func overlayEnv(cfg *Config) {
	set := func(dst *string, key string) {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			*dst = v
		}
	}
	set(&cfg.Addr, "QTCLOUD_META_ADDR")
	set(&cfg.APIBaseURL, "QTCLOUD_META_API_BASE_URL")
	set(&cfg.StoreDriver, "QTCLOUD_META_STORE_DRIVER")
	set(&cfg.StorePath, "QTCLOUD_META_STORE_PATH")
	set(&cfg.StoreKey, "QTCLOUD_META_STORE_KEY")
	set(&cfg.CategoriesKey, "QTCLOUD_META_CATEGORIES_KEY")
	set(&cfg.OntologyPrefix, "QTCLOUD_META_ONTOLOGY_PREFIX")
	set(&cfg.GoldenPrefix, "QTCLOUD_META_GOLDEN_PREFIX")
	set(&cfg.MappingPrefix, "QTCLOUD_META_MAPPING_PREFIX")
	set(&cfg.CounterPrefix, "QTCLOUD_META_COUNTER_PREFIX")
	set(&cfg.InboxPrefix, "QTCLOUD_META_INBOX_PREFIX")
	set(&cfg.QuarantinePrefix, "QTCLOUD_META_QUARANTINE_PREFIX")
	set(&cfg.OSSEndpoint, "QTCLOUD_OSS_ENDPOINT")
	set(&cfg.OSSAccessKeyID, "QTCLOUD_OSS_ACCESS_KEY_ID")
	set(&cfg.OSSAccessKeySecret, "QTCLOUD_OSS_ACCESS_KEY_SECRET")
	set(&cfg.LogLevel, "QTCLOUD_META_LOG_LEVEL")
	set(&cfg.LogFormat, "QTCLOUD_META_LOG_FORMAT")

	cfg.APIBaseURL = strings.TrimRight(cfg.APIBaseURL, "/")
	cfg.StoreDriver = strings.ToLower(cfg.StoreDriver)
	cfg.OSSEndpoint = strings.TrimRight(cfg.OSSEndpoint, "/")
	cfg.LogLevel = strings.ToLower(cfg.LogLevel)
	cfg.LogFormat = strings.ToLower(cfg.LogFormat)
}

// AuthBase 身份云上游基址：网关下的 /qtcloud-auth，由 toolkit 统一派生。
func (c *Config) AuthBase() string { return identity.AuthBaseURL(c.APIBaseURL) }

// Validate 启动前校验；不合法即失败。
func (c *Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("监听地址为空（QTCLOUD_META_ADDR）")
	}
	if strings.TrimSpace(c.CategoriesKey) == "" {
		return errors.New("范畴对象键为空（QTCLOUD_META_CATEGORIES_KEY）")
	}
	for _, check := range []struct {
		name string
		val  string
		env  string
	}{
		{"本体前缀", c.OntologyPrefix, "QTCLOUD_META_ONTOLOGY_PREFIX"},
		{"黄金记录前缀", c.GoldenPrefix, "QTCLOUD_META_GOLDEN_PREFIX"},
		{"映射前缀", c.MappingPrefix, "QTCLOUD_META_MAPPING_PREFIX"},
		{"计数器前缀", c.CounterPrefix, "QTCLOUD_META_COUNTER_PREFIX"},
		{"inbox 前缀", c.InboxPrefix, "QTCLOUD_META_INBOX_PREFIX"},
		{"隔离区前缀", c.QuarantinePrefix, "QTCLOUD_META_QUARANTINE_PREFIX"},
	} {
		if strings.TrimSpace(check.val) == "" {
			return fmt.Errorf("%s为空（%s）", check.name, check.env)
		}
	}
	switch c.StoreDriver {
	case "file":
		if c.StorePath == "" {
			return errors.New("store_driver=file 但缺本地目录路径（QTCLOUD_META_STORE_PATH）")
		}
	case "oss":
		if c.StorePath == "" {
			return errors.New("store_driver=oss 但缺桶名（QTCLOUD_META_STORE_PATH）")
		}
		if c.OSSEndpoint == "" || c.OSSAccessKeyID == "" || c.OSSAccessKeySecret == "" {
			return errors.New("store_driver=oss 但 OSS 连接信息未配齐" +
				"（QTCLOUD_OSS_ENDPOINT / QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET），拒绝启动")
		}
	default:
		return fmt.Errorf("未知的存储驱动：%s（只支持 file / oss）", c.StoreDriver)
	}
	if c.LogLevel != "" {
		switch c.LogLevel {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("未知的日志级别：%s（只支持 debug / info / warn / error）", c.LogLevel)
		}
	}
	if c.LogFormat != "" && c.LogFormat != "text" && c.LogFormat != "json" {
		return fmt.Errorf("未知的日志格式：%s（只支持 text / json）", c.LogFormat)
	}
	return nil
}

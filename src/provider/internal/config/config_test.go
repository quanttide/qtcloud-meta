package config

import (
	"os"
	"path/filepath"
	"testing"
)

// clearEnv 清掉本包认的环境变量，测试只看三段式本身。
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"CONFIG_PATH",
		"QTCLOUD_META_ADDR",
		"QTCLOUD_META_API_BASE_URL",
		"QTCLOUD_META_STORE_DRIVER",
		"QTCLOUD_META_STORE_PATH",
		"QTCLOUD_META_STORE_KEY",
		"QTCLOUD_META_CATEGORIES_KEY",
		"QTCLOUD_META_ONTOLOGY_KEY",
		"QTCLOUD_META_GOLDEN_PREFIX",
		"QTCLOUD_META_MAPPING_PREFIX",
		"QTCLOUD_META_COUNTER_KEY",
		"QTCLOUD_META_INBOX_PREFIX",
		"QTCLOUD_META_QUARANTINE_PREFIX",
		"QTCLOUD_META_LOG_LEVEL",
		"QTCLOUD_META_LOG_FORMAT",
		"QTCLOUD_OSS_ENDPOINT",
		"QTCLOUD_OSS_ACCESS_KEY_ID",
		"QTCLOUD_OSS_ACCESS_KEY_SECRET",
	} {
		t.Setenv(key, "")
	}
}

func writeConfig(t *testing.T, raw string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// 第一段：没人认领的项走默认值。
func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := Defaults(); *cfg != *want {
		t.Fatalf("默认配置 = %+v, want %+v", cfg, want)
	}
	if cfg.Addr != ":8080" || cfg.APIBaseURL != "https://api.quanttide.com" {
		t.Fatalf("地址默认值不对：%+v", cfg)
	}
	if cfg.StoreDriver != "file" || cfg.StorePath != "data" {
		t.Fatalf("存储默认值不对：%+v", cfg)
	}
	if cfg.CategoriesKey != "categories.json" {
		t.Fatalf("范畴对象键默认值 = %q, want categories.json", cfg.CategoriesKey)
	}
	if cfg.OntologyKey != "ontology/customer.yaml" || cfg.GoldenPrefix != "golden/customer/" ||
		cfg.MappingPrefix != "mapping/" || cfg.CounterKey != "counter/customer_seq.txt" ||
		cfg.InboxPrefix != "inbox/" || cfg.QuarantinePrefix != "quarantine/" {
		t.Fatalf("主数据对象布局默认值不对：%+v", cfg)
	}
}

// 本体对象键与主数据前缀统一走三段式，环境变量前缀仍是 QTCLOUD_META_。
func TestMDMLayoutConfigThreeStage(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"ontology_key":"onto/c.yaml","golden_prefix":"g/c/"}`))
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OntologyKey != "onto/c.yaml" || cfg.GoldenPrefix != "g/c/" {
		t.Fatalf("JSON 段没生效：ontology=%q golden=%q", cfg.OntologyKey, cfg.GoldenPrefix)
	}
	t.Setenv("QTCLOUD_META_ONTOLOGY_KEY", "env/onto.yaml")
	t.Setenv("QTCLOUD_META_INBOX_PREFIX", "env-inbox/")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OntologyKey != "env/onto.yaml" || cfg.InboxPrefix != "env-inbox/" {
		t.Fatalf("环境变量没盖过 JSON：ontology=%q inbox=%q", cfg.OntologyKey, cfg.InboxPrefix)
	}
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"ontology_key":""}`))
	if _, err := Load(); err == nil {
		t.Fatal("本体对象键为空要启动失败")
	}
}

// 范畴对象键：JSON 段可覆盖，环境变量覆盖 JSON，空值被拒。
func TestCategoriesKeyConfig(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"categories_key":"from-json.json"}`))
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CategoriesKey != "from-json.json" {
		t.Fatalf("JSON 段没生效：categories_key = %q", cfg.CategoriesKey)
	}

	t.Setenv("QTCLOUD_META_CATEGORIES_KEY", "from-env.json")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.CategoriesKey != "from-env.json" {
		t.Fatalf("环境变量没盖过 JSON：categories_key = %q", cfg.CategoriesKey)
	}

	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"categories_key":""}`))
	if _, err := Load(); err == nil {
		t.Fatal("范畴对象键为空要启动失败")
	}
}

// 三段顺序：默认值 → CONFIG_PATH JSON → 环境变量逐项覆盖。
func TestLoadThreeStageOrder(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"addr":":9090","store_path":"/data/from-json","log_level":"debug"}`))
	t.Setenv("QTCLOUD_META_ADDR", ":7070")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != ":7070" {
		t.Fatalf("环境变量没盖过 JSON：addr = %q", cfg.Addr)
	}
	if cfg.StorePath != "/data/from-json" {
		t.Fatalf("JSON 段没生效：store_path = %q", cfg.StorePath)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("JSON 段没生效：log_level = %q", cfg.LogLevel)
	}
	if cfg.StoreDriver != "file" || cfg.StoreKey != "meta.json" {
		t.Fatalf("默认值段被抹掉：driver=%q key=%q", cfg.StoreDriver, cfg.StoreKey)
	}
}

func TestLoadRejectsBadJSON(t *testing.T) {
	clearEnv(t)
	t.Setenv("CONFIG_PATH", writeConfig(t, `{"addr":`))

	if _, err := Load(); err == nil {
		t.Fatal("CONFIG_PATH 不合法要启动失败")
	}
}

// oss 驱动缺凭证：启动失败，不给空默认、不静默降级到 file。
func TestLoadRejectsOSSWithoutCredentials(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_META_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_META_STORE_PATH", "qtcloud-meta-provider")

	if _, err := Load(); err == nil {
		t.Fatal("oss 缺凭证必须启动失败")
	}
}

func TestLoadRejectsUnknownDriver(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_META_STORE_DRIVER", "memory")

	if _, err := Load(); err == nil {
		t.Fatal("未知驱动要启动失败")
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	clearEnv(t)
	t.Setenv("QTCLOUD_META_LOG_LEVEL", "verbose")

	if _, err := Load(); err == nil {
		t.Fatal("未知日志级别要启动失败")
	}
}

// AuthBase 必须经 toolkit 派生：<base>/qtcloud-auth，尾斜杠不拼双斜杠。
func TestAuthBase(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.AuthBase(), "https://api.quanttide.com/qtcloud-auth"; got != want {
		t.Fatalf("auth base = %q, want %q", got, want)
	}

	t.Setenv("QTCLOUD_META_API_BASE_URL", "http://127.0.0.1:9000/")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.AuthBase(), "http://127.0.0.1:9000/qtcloud-auth"; got != want {
		t.Fatalf("auth base = %q, want %q", got, want)
	}
}

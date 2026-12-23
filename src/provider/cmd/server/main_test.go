package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/api"
	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// 身份客户端要注入 15 秒超时的 http.Client：toolkit 默认 5 秒会在容器冷启动时
// 被首次 TLS 握手吃满。
func TestNewIdentityClientTimeout(t *testing.T) {
	cfg := &config.Config{APIBaseURL: "https://api.quanttide.com"}
	client := newIdentityClient(cfg)
	if client.BaseURL != "https://api.quanttide.com/qtcloud-auth" {
		t.Fatalf("BaseURL = %q", client.BaseURL)
	}
	if client.HTTPClient == nil || client.HTTPClient.Timeout != 15*time.Second {
		t.Fatalf("HTTPClient 超时 = %v, want %v", client.HTTPClient, 15*time.Second)
	}
}

func TestShutdownTimeout(t *testing.T) {
	if shutdownTimeout != 10*time.Second {
		t.Fatalf("shutdownTimeout = %v, want 10s", shutdownTimeout)
	}
}

// 启动路径：第二份 store 读失败（目录占住对象名）必须让装配报错、拒绝启动。
func TestCategoriesStartupRejectsLoadFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "categories.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := store.New(store.Config{Driver: "file", Path: dir, Key: "categories.json"})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	if _, err := api.LoadCategories(st); err == nil {
		t.Fatal("Load 读失败必须报错，启动路径据此拒绝启动")
	}
}

// 启动路径：对象尚未上传（found=false）不报错，进程照常启动。
func TestCategoriesStartupAllowsMissingObject(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(store.Config{Driver: "file", Path: dir, Key: "categories.json"})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	cats, err := api.LoadCategories(st)
	if err != nil {
		t.Fatalf("found=false 不该拦启动：%v", err)
	}
	if cats.Found() {
		t.Fatal("缺对象时 Found 应为 false")
	}
}

package store

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fixtureObject struct {
	key  string
	data []byte
}

func multiObjectFixture() []fixtureObject {
	return []fixtureObject{
		{"ontology/category.yaml", []byte("slug: category\nentity: 范畴\n")},
		{"golden/category/index.json", []byte("{}")},
		{"golden/category/MDM-F-000001.json", []byte(`{"mdm_id":"MDM-F-000001"}`)},
		{"inbox/a.json", []byte(`{"source_sys":"crm"}`)},
		{"inbox/sub/", []byte{}},
		{"inbox/sub/b.json", []byte(`{"x":1}`)},
	}
}

func checkMultiObjectShape(t *testing.T, st Store) {
	t.Helper()
	fixture := multiObjectFixture()
	for _, obj := range fixture {
		if err := st.Put(obj.key, obj.data); err != nil {
			t.Fatalf("Put %s: %v", obj.key, err)
		}
	}
	for _, obj := range fixture {
		raw, found, err := st.Get(obj.key)
		if err != nil || !found {
			t.Fatalf("Get %s: found=%v err=%v", obj.key, found, err)
		}
		if !bytes.Equal(raw, obj.data) {
			t.Fatalf("Get %s = %q, want %q", obj.key, raw, obj.data)
		}
	}
	if raw, found, err := st.Get("inbox/missing.json"); err != nil || found || raw != nil {
		t.Fatalf("Get 不存在对象应 found=false nil error：raw=%q found=%v err=%v", raw, found, err)
	}

	wantInbox := []Object{
		{Key: "inbox/a.json", Size: int64(len(`{"source_sys":"crm"}`))},
		{Key: "inbox/sub/", Size: 0},
		{Key: "inbox/sub/b.json", Size: int64(len(`{"x":1}`))},
	}
	got, err := st.List("inbox/")
	if err != nil {
		t.Fatalf("List inbox/: %v", err)
	}
	if !reflect.DeepEqual(got, wantInbox) {
		t.Fatalf("List inbox/ = %+v, want %+v", got, wantInbox)
	}

	got, err = st.List("inbox/sub/")
	if err != nil {
		t.Fatalf("List inbox/sub/: %v", err)
	}
	wantSub := []Object{{Key: "inbox/sub/b.json", Size: int64(len(`{"x":1}`))}}
	if !reflect.DeepEqual(got, wantSub) {
		t.Fatalf("List inbox/sub/ = %+v, want %+v（不报遍历起点自身）", got, wantSub)
	}

	got, err = st.List("golden/category/")
	if err != nil {
		t.Fatalf("List golden/category/: %v", err)
	}
	wantGolden := []Object{
		{Key: "golden/category/MDM-F-000001.json", Size: int64(len(`{"mdm_id":"MDM-F-000001"}`))},
		{Key: "golden/category/index.json", Size: int64(len(`{}`))},
	}
	if !reflect.DeepEqual(got, wantGolden) {
		t.Fatalf("List golden/category/ = %+v, want %+v", got, wantGolden)
	}

	if err := st.Delete("inbox/a.json"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := st.Get("inbox/a.json"); err != nil || found {
		t.Fatalf("Delete 后 Get 应 found=false：found=%v err=%v", found, err)
	}
	if err := st.Delete("inbox/a.json"); err != nil {
		t.Fatalf("Delete 不存在对象应幂等成功：%v", err)
	}
	got, err = st.List("inbox/")
	if err != nil {
		t.Fatalf("List after delete: %v", err)
	}
	if len(got) != 2 || got[0].Key != "inbox/sub/" || got[1].Key != "inbox/sub/b.json" {
		t.Fatalf("Delete 后 List = %+v", got)
	}
}

// file 驱动多对象读写与列举形状。
func TestFileStoreMultiObject(t *testing.T) {
	dir := t.TempDir()
	st, err := New(Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("New(file): %v", err)
	}
	checkMultiObjectShape(t, st)
	if _, err := os.Stat(filepath.Join(dir, "golden/category/index.json")); err != nil {
		t.Fatalf("对象未落到本地目录：%v", err)
	}
}

// oss 驱动多对象读写与列举形状（httptest 假 OSS 服务），与 file 驱动同形。
func TestOSSStoreMultiObject(t *testing.T) {
	st, _, _ := newOSSStoreForTest(t)
	checkMultiObjectShape(t, st)
}

// 列举读失败一律报错，不伪装成空。
func TestOSSStoreListFailureErrors(t *testing.T) {
	st, fake, _ := newOSSStoreForTest(t)
	fake.broken = true
	if _, err := st.List("inbox/"); err == nil {
		t.Fatal("列举失败必须报错")
	}
	fake.broken = false
	fake.noBucket = true
	if _, err := st.List(""); err == nil {
		t.Fatal("桶不存在时列举必须报错")
	}
}

// file 驱动：读失败（同名目录占住对象键）必须报错，不伪装成不存在。
func TestFileStoreMultiGetReportsReadFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "broken", "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := New(Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("New(file): %v", err)
	}
	if _, found, err := st.Get("broken"); err == nil || found {
		t.Fatalf("读目录同名对象必须报错：found=%v err=%v", found, err)
	}
}

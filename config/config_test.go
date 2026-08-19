package config

import "testing"

// TestNormalizeDefaults 验证空字段回填默认值。
func TestNormalizeDefaults(t *testing.T) {
	c, err := Normalize(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.Web != "web" {
		t.Fatalf("defaults %+v", c)
	}
}

// TestNormalizeBadAddr 验证非法地址报错。
func TestNormalizeBadAddr(t *testing.T) {
	if _, err := Normalize(Config{Dir: "d", Addr: "bad"}); err == nil {
		t.Fatal("want bad addr error")
	}
}

// TestValidateHelpers 验证各校验助手。
func TestValidateHelpers(t *testing.T) {
	if !ValidDir("data") {
		t.Fatal("valid dir")
	}
	if ValidDir("") || ValidDir("/") {
		t.Fatal("invalid dir accepted")
	}
	if !ValidAddr(":8080") {
		t.Fatal("valid addr")
	}
	if ValidAddr("bad") {
		t.Fatal("invalid addr accepted")
	}
	if !ValidName("x") || ValidName("  ") {
		t.Fatal("name validation")
	}
	if !ValidSize(1) || ValidSize(0) || ValidSize(-1) {
		t.Fatal("size validation")
	}
}

// TestPaths 验证路径构造助手。
func TestPaths(t *testing.T) {
	if got := SQLitePath("d"); got != "d/relay.sqlite" {
		t.Fatalf("sqlite path %q", got)
	}
	if got := WALPath("d"); got != "d/journal.wal" {
		t.Fatalf("wal path %q", got)
	}
	if got := PartsDir("d"); got != "d/parts" {
		t.Fatalf("parts dir %q", got)
	}
	if got := ObjectsDir("d"); got != "d/objects" {
		t.Fatalf("objects dir %q", got)
	}
}

// TestEnvPrefix 验证环境变量前缀。
func TestEnvPrefix(t *testing.T) {
	if EnvPrefix() != "CHUNKRELAY" {
		t.Fatalf("env prefix %q", EnvPrefix())
	}
}

package config

import (
	"fmt"
	"os"
	"strings"
)

// Config 汇总服务运行所需的可调参数，均来自命令行或环境变量。
type Config struct {
	Dir  string
	Addr string
	Web  string
}

// FromEnv 用环境变量覆盖 base 中对应字段，前缀由 EnvPrefix 给出。
func FromEnv(base Config) Config {
	p := EnvPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	return base
}

// Normalize 规范化空字段并校验 addr 合法性，返回带默认值的配置或错误。
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if !ValidAddr(c.Addr) {
		return c, fmt.Errorf("invalid addr %q", c.Addr)
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("invalid dir %q", c.Dir)
	}
	return c, nil
}

// EnvPrefix 返回环境变量前缀，由模块名 chunkrelay 大写化得到。
func EnvPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("chunkrelay", "-", "_"))
}

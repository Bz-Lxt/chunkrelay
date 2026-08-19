package engine

import (
	"sync"

	"github.com/Bz-Lxt/chunkrelay/clock"
	"github.com/Bz-Lxt/chunkrelay/config"
	"github.com/Bz-Lxt/chunkrelay/metric"
	"github.com/Bz-Lxt/chunkrelay/store"
	"github.com/Bz-Lxt/chunkrelay/wal"
)

// MaxActive 是并发活跃会话上限，超出即拒绝 Start，避免磁盘被无界撑大。
const MaxActive = 1024

// Relay 是分块中继引擎，组合 SQLite 状态库、预写日志与分片文件目录，
// 所有公开写方法都在同一互斥锁下串行化，保证并行调用不产生数据竞争。
type Relay struct {
	mu      sync.Mutex
	cfg     config.Config
	db      *store.DB
	wal     *wal.Journal
	clock   clock.Clock
	metric  *metric.Counters
	events  *metric.Journal
	active  int
	objects string
	parts   string
	hot     sync.Map // sessionID -> *progress，内存里镜像每会话已收字节
}

// Open 按配置创建或打开一个中继实例：初始化 SQLite、预写日志，
// 再重放 WAL 把“已提交但未入库”的状态补齐，使最后一次成功提交可见。
func Open(cfg config.Config) (*Relay, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	r := &Relay{
		cfg:     cfg,
		db:      db,
		wal:     j,
		clock:   clk,
		metric:  metric.New(),
		events:  metric.NewJournal(128),
		objects: config.ObjectsDir(cfg.Dir),
		parts:   config.PartsDir(cfg.Dir),
	}
	if err := r.replay(); err != nil {
		_ = r.Close()
		return nil, err
	}
	return r, nil
}

// Close 依次关闭预写日志与数据库，重复调用安全。
func (r *Relay) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.wal != nil {
		_ = r.wal.Close()
	}
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// Config 返回归一化后的配置，供 HTTP 与运维页使用。
func (r *Relay) Config() config.Config { return r.cfg }

// Clock 返回引擎所用时钟，便于测试注入。
func (r *Relay) Clock() clock.Clock { return r.clock }

// SetClock 替换时钟，仅用于测试前的注入；生产路径使用北京时间。
func (r *Relay) SetClock(clk clock.Clock) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clock = clock.Resolve(clk)
}

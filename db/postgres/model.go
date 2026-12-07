package postgres

import (
	"context"

	"github.com/NeverStopDreamingWang/goi/v3"
)

// Settings 定义模型的 Schema、表名和迁移配置
type Settings struct {
	Schema    string // Schema 名称，空时使用 public
	TableName string // 表名

	// 自定义配置
	Settings goi.Params
}

// Model 提供模型的数据库配置
type Model interface {
	ModelSet() *Settings
}

// BeforeMigrator 为模型提供可选的建表前钩子，表已存在时不调用。
// ctx 为迁移上下文，engine 为本轮迁移副本；返回错误时停止迁移。
type BeforeMigrator interface {
	BeforeMigrate(ctx context.Context, engine *Engine) error
}

// AfterMigrator 为模型提供可选的建表后钩子，仅在新建表成功后调用。
// ctx 为迁移上下文，engine 与前置钩子共用同一迁移副本；返回错误时停止迁移。
type AfterMigrator interface {
	AfterMigrate(ctx context.Context, engine *Engine) error
}

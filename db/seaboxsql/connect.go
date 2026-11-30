package seaboxsql

import (
	"github.com/NeverStopDreamingWang/goi/v3"
	"github.com/NeverStopDreamingWang/goi/v3/db"
	"github.com/NeverStopDreamingWang/goi/v3/db/mysql"
	"github.com/NeverStopDreamingWang/goi/v3/db/oracle"
	"github.com/NeverStopDreamingWang/goi/v3/db/postgres"
	"github.com/NeverStopDreamingWang/goi/v3/internal/i18n"
)

const driverName = "seaboxsql"

func init() {
	db.Register(driverName, factory)
}

// factory 按兼容模式创建对应方言的操作实例。
func factory(name string, database *goi.Database) db.Engine {
	return ConnectDatabase(name, database)
}

// ConnectDatabase 按 SeaBoxSQL 配置创建对应数据库方言的操作实例
//
// 参数:
//   - name: string 连接配置名称
//   - database: *goi.Database 非 nil 的连接管理器，通过 Config.Get 读取配置
//
// 返回:
//   - db.Engine: Mode 对应的 postgres、mysql 或 oracle 引擎
//
// 说明:
//   - 不校验 Engine 名称；底层连接仍由 database.DB() 提供，不切换驱动
//   - nil 配置或空 Mode 使用 PostgreSQL 方言；不要传入 nil 配置指针，不修改服务端模式
//   - 配置读取失败或模式未知时，在获取连接池前 panic
//   - 占位符、标识符和列解析器均继承所选方言，连接级非 nil 策略优先覆盖
//   - 兼容模式不保证驱动参数格式相同；实际驱动有差异时通过 EngineOptions 覆盖
//   - 模型和校验使用所选方言包；具体 SeaBoxSQL 版本及驱动兼容性需自行验证
func ConnectDatabase(name string, database *goi.Database) db.Engine {
	var config Config
	// 空配置保留默认值，具体配置通过 Config.Get 读取。
	if database.Config != nil {
		if err := database.Config.Get(&config); err != nil {
			panic(err)
		}
	}
	switch config.Mode {
	case "", ModePostgreSQL:
		return postgres.ConnectDatabase(name, database, config.EngineOptions)
	case ModeMySQL:
		return mysql.ConnectDatabase(name, database, config.EngineOptions)
	case ModeOracle:
		return oracle.ConnectDatabase(name, database, config.EngineOptions)
	default:
		panic(i18n.T("db.compatibility_mode_is_not_supported", map[string]any{
			"engine": driverName,
			"mode":   config.Mode,
		}))
	}
}

// Connect 按全局配置创建 SeaBoxSQL 操作实例
//
// 参数:
//   - name: string 连接配置名称
//
// 返回:
//   - db.Engine: 兼容模式对应的具体引擎，完整 ORM 方法需通过对应类型调用
//
// 说明:
//   - 配置不存在或 Engine 不是 seaboxsql 时 panic
//   - 可用 db.Connect[*mysql.Engine] 等泛型入口取得具体类型；类型须与 Mode 一致
func Connect(name string) db.Engine {
	database, ok := goi.Settings.Databases[name]
	if !ok {
		panic(i18n.T("db.databases_not_error", map[string]any{"name": name}))
	}
	if database.Engine != driverName {
		panic(i18n.T("db.engine_type_is_not_match", map[string]any{
			"want_type": driverName,
			"got_type":  database.Engine,
		}))
	}
	return ConnectDatabase(name, database)
}

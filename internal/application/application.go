package application

import (
	"context"
	"fmt"
	"log"

	"github.com/tokmz/qi"
	"github.com/tokmz/qi/pkg/cache"
	"github.com/tokmz/qi/pkg/config"
	"github.com/tokmz/qi/pkg/i18n"
	"github.com/tokmz/qi/pkg/job"
	"github.com/tokmz/qi/pkg/job/storage"
	"github.com/tokmz/qi/pkg/logger"
	"github.com/tokmz/qi/pkg/openapi"
	"github.com/tokmz/qi/pkg/orm"
	"github.com/tokmz/qi/pkg/tracing"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Application 应用实例，管理所有组件的生命周期
type Application struct {
	config    *Config
	cfg       *config.Config
	engine    *qi.Engine
	logger    logger.Logger
	tracing   *trace.TracerProvider
	cache     cache.Cache
	db        *gorm.DB
	scheduler *job.DefaultScheduler
}

// Config 获取应用配置
func (a *Application) Config() *Config { return a.config }

// Cfg 获取配置加载器
func (a *Application) Cfg() *config.Config { return a.cfg }

// Engine 获取路由引擎
func (a *Application) Engine() *qi.Engine { return a.engine }

// Logger 获取日志记录器
func (a *Application) Logger() logger.Logger { return a.logger }

// Tracing 获取分布式跟踪
func (a *Application) Tracing() *trace.TracerProvider { return a.tracing }

// Cache 获取缓存存储
func (a *Application) Cache() cache.Cache { return a.cache }

// DB 获取数据库连接
func (a *Application) DB() *gorm.DB { return a.db }

// Scheduler 获取任务调度器
func (a *Application) Scheduler() *job.DefaultScheduler { return a.scheduler }

// ComponentStatus 组件状态
type ComponentStatus struct {
	Name    string `json:"name"`
	Healthy bool   `json:"healthy"`
	Message string `json:"message,omitempty"`
}

// HealthStatus 健康检查状态
type HealthStatus struct {
	Healthy    bool              `json:"healthy"`
	Components []ComponentStatus `json:"components"`
}

// HealthCheck 检查所有组件的健康状态
func (a *Application) HealthCheck(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Healthy:    true,
		Components: make([]ComponentStatus, 0),
	}

	// 检查数据库
	if a.db != nil {
		sqlDB, err := a.db.DB()
		if err != nil {
			status.Components = append(status.Components, ComponentStatus{
				Name:    "database",
				Healthy: false,
				Message: err.Error(),
			})
			status.Healthy = false
		} else if err := sqlDB.PingContext(ctx); err != nil {
			status.Components = append(status.Components, ComponentStatus{
				Name:    "database",
				Healthy: false,
				Message: err.Error(),
			})
			status.Healthy = false
		} else {
			status.Components = append(status.Components, ComponentStatus{
				Name:    "database",
				Healthy: true,
			})
		}
	}

	// 检查缓存
	if a.cache != nil {
		testKey := "__health_check__"
		if err := a.cache.Set(ctx, testKey, "ok", 0); err != nil {
			status.Components = append(status.Components, ComponentStatus{
				Name:    "cache",
				Healthy: false,
				Message: err.Error(),
			})
			status.Healthy = false
		} else {
			_ = a.cache.Delete(ctx, testKey)
			status.Components = append(status.Components, ComponentStatus{
				Name:    "cache",
				Healthy: true,
			})
		}
	}

	// 检查调度器
	if a.scheduler != nil {
		status.Components = append(status.Components, ComponentStatus{
			Name:    "scheduler",
			Healthy: true,
		})
	}

	// 检查日志
	if a.logger != nil {
		status.Components = append(status.Components, ComponentStatus{
			Name:    "logger",
			Healthy: true,
		})
	}

	return status
}

// New 从配置文件创建应用实例
func New(configPath string) (*Application, error) {
	a := &Application{}
	cfg := config.New(
		config.WithConfigFile(configPath), // 指定文件路径
		// 监控
		config.WithAutoWatch(true), // 自动开启文件监控
		config.WithProtected(true), // 保护模式
		config.WithOnChange(func() { // 变更回调（非保护模式）
			if a != nil && a.logger != nil {
				a.logger.Info("配置文件更新成功")
			} else {
				log.Println("配置文件更新成功")
			}
		}),
		config.WithOnError(func(err error) { // 错误回调
			if a != nil && a.logger != nil {
				a.logger.Info("配置文件更新失败", zap.Error(err))
			} else {
				log.Printf("配置文件更新失败: %v\n", err)
			}
		}),
	)

	if err := cfg.Load(); err != nil {
		return nil, fmt.Errorf("配置文件加载失败：%v\n", err)
	}

	a.config = &Config{}
	if err := cfg.Unmarshal(a.config); err != nil {
		return nil, fmt.Errorf("配置文件解析失败：%v\n", err)
	}
	a.cfg = cfg

	return a, nil
}

// Init 初始化应用组件
func (a *Application) Init() error {
	if err := a.initTracing(); err != nil {
		return err
	}

	if err := a.initLogger(); err != nil {
		return err
	}

	if err := a.initOrm(); err != nil {
		return err
	}

	if err := a.initCache(); err != nil {
		return err
	}

	if err := a.initJob(); err != nil {
		return err
	}

	if err := a.initEngine(); err != nil {
		return err
	}

	return nil
}

func (a *Application) initEngine() error {
	cfg := a.config.Server
	opts := []qi.Option{
		qi.WithMode(cfg.Mode),
		qi.WithAddr(cfg.Server.Addr),
		qi.WithWriteTimeout(cfg.Server.WriteTimeout),
		qi.WithReadTimeout(cfg.Server.ReadTimeout),
		qi.WithIdleTimeout(cfg.Server.IdleTimeout),
		qi.WithMaxHeaderBytes(cfg.Server.MaxHeaderBytes),
		qi.WithMaxMultipartMemory(cfg.MaxMultipartMemory),
		qi.WithAfterShutdown(func() {
			ctx, cancel := context.WithTimeout(context.Background(), cfg.Shutdown.Timeout)
			defer cancel()
			if err := a.closeComponents(ctx); err != nil {
				a.logger.Error("关闭组件失败: " + err.Error())
			}
		}),
		qi.WithBeforeShutdown(func() {}),
		qi.WithShutdownTimeout(cfg.Shutdown.Timeout),
		qi.WithTrustedProxies(cfg.TrustedProxies...),
	}

	if cfg.I18n != nil {
		opts = append(opts, qi.WithI18n(&i18n.Config{
			DefaultLanguage: cfg.I18n.DefaultLanguage,
			Languages:       cfg.I18n.Languages,
			Dir:             cfg.I18n.Dir,
			Pattern:         cfg.I18n.Pattern,
			Lazy:            cfg.I18n.Lazy,
			VarLeft:         cfg.I18n.VarLeft,
			VarRight:        cfg.I18n.VarRight,
		}))
	}

	if cfg.OpenAPI != nil {
		opts = append(opts, qi.WithOpenAPI(&openapi.Config{
			Title:       cfg.OpenAPI.Title,
			Version:     cfg.OpenAPI.Version,
			Description: cfg.OpenAPI.Description,
			Path:        cfg.OpenAPI.Path,
			SwaggerUI:   cfg.OpenAPI.SwaggerUI,
			Servers: func() []openapi.Server {
				servers := make([]openapi.Server, len(cfg.OpenAPI.Servers))
				for i, s := range cfg.OpenAPI.Servers {
					servers[i] = openapi.Server{URL: s.URL, Description: s.Description}
				}
				return servers
			}(),
			SecuritySchemes: nil,
		}))
	}

	a.engine = qi.New(opts...)
	return nil
}

// initTracing 初始化 tracing 组件
func (a *Application) initTracing() error {
	cfg := a.config.Tracing
	if !cfg.Enabled {
		return nil
	}
	provider, err := tracing.NewTracerProvider(&tracing.Config{
		ServiceName:        cfg.ServiceName,
		ServiceVersion:     cfg.ServiceVersion,
		Environment:        cfg.Environment,
		ExporterType:       cfg.ExporterType,
		ExporterEndpoint:   cfg.ExporterEndpoint,
		ExporterHeaders:    cfg.ExporterHeaders,
		Insecure:           cfg.Insecure,
		SamplingRate:       cfg.SamplingRate,
		SamplingType:       cfg.SamplingType,
		Enabled:            cfg.Enabled,
		ResourceAttributes: cfg.ResourceAttributes,
		BatchTimeout:       cfg.BatchTimeout,
		MaxExportBatchSize: cfg.MaxExportBatchSize,
		MaxQueueSize:       cfg.MaxQueueSize,
	})

	if err != nil {
		return fmt.Errorf("tracing 初始化失败：%v\n", err)
	}
	a.tracing = provider
	return nil
}

// initLogger 初始化日志记录器
func (a *Application) initLogger() error {
	cfg := a.config.Logger
	var lever logger.Level
	switch cfg.Level {
	case "debug":
		lever = logger.DebugLevel
	case "info":
		lever = logger.InfoLevel
	case "warn":
		lever = logger.WarnLevel
	case "error":
		lever = logger.ErrorLevel
	default:
		lever = logger.InfoLevel
	}
	l, err := logger.New(&logger.Config{
		Level:   logger.Level(lever),
		Format:  logger.Format(cfg.Format),
		Console: cfg.Console,
		File:    cfg.File,
		Rotate: func() *logger.RotateConfig {
			if cfg.Rotate == nil {
				return nil
			}
			return &logger.RotateConfig{
				Filename:   cfg.File,
				MaxSize:    cfg.Rotate.MaxSize,
				MaxAge:     cfg.Rotate.MaxAge,
				MaxBackups: cfg.Rotate.MaxBackups,
				LocalTime:  true,
				Compress:   cfg.Rotate.Compress,
			}
		}(),
		Sampling: func() *logger.SamplingConfig {
			if cfg.Sampling == nil {
				return nil
			}
			return &logger.SamplingConfig{
				Initial:    cfg.Sampling.Initial,
				Thereafter: cfg.Sampling.Thereafter,
			}
		}(),
		BufferSize:       cfg.BufferSize,
		EnableCaller:     &cfg.EnableCaller,
		EnableStacktrace: &cfg.EnableStacktrace,
		Hooks:            nil,
	})
	if err != nil {
		return fmt.Errorf("日志初始化失败：%v\n", err)
	}
	a.logger = l
	return nil
}

// initOrm 初始化 orm 组件
func (a *Application) initOrm() error {
	cfg := a.config.Orm

	db, err := orm.New(&orm.Config{
		Type:                   orm.DBType(cfg.Type),
		DSN:                    cfg.DSN,
		MaxIdleConns:           cfg.MaxIdleConns,
		MaxOpenConns:           cfg.MaxOpenConns,
		ConnMaxLifetime:        cfg.ConnMaxLifetime,
		ConnMaxIdleTime:        cfg.ConnMaxIdleTime,
		SkipDefaultTransaction: cfg.SkipDefaultTransaction,
		PrepareStmt:            cfg.PrepareStmt,
		DisableAutomaticPing:   cfg.DisableAutomaticPing,
		LogLevel:               cfg.LogLevel,
		SlowThreshold:          cfg.SlowThreshold,
		Colorful:               cfg.Colorful,
		TablePrefix:            cfg.TablePrefix,
		SingularTable:          cfg.SingularTable,
		DryRun:                 cfg.DryRun,
		ReadWriteSplit: func() *orm.ReadWriteSplitConfig {
			if cfg.ReadWriteSplit == nil {
				return nil
			}
			return &orm.ReadWriteSplitConfig{
				Sources:         cfg.ReadWriteSplit.Sources,
				Policy:          cfg.ReadWriteSplit.Policy,
				MaxIdleConns:    &cfg.MaxIdleConns,
				MaxOpenConns:    &cfg.MaxOpenConns,
				ConnMaxLifetime: &cfg.ConnMaxLifetime,
				ConnMaxIdleTime: &cfg.ConnMaxIdleTime,
			}
		}(),
	})

	if err != nil {
		return fmt.Errorf("orm 初始化失败：%v\n", err)
	}

	// 注册链路追踪插件（如果启用）
	if a.config.Tracing.Enabled {
		tracingPlugin := orm.NewTracingPlugin(orm.WithSQLTrace(false)) // 默认不记录 SQL，避免敏感数据泄露
		if err := db.Use(tracingPlugin); err != nil {
			a.logger.Warn("注册 ORM 链路追踪插件失败", zap.Error(err))
		} else {
			a.logger.Info("ORM 链路追踪插件已启用")
		}
	}

	a.db = db
	return nil
}

// initCache 初始化缓存组件
func (a *Application) initCache() error {
	cfg := a.config.Cache
	c, err := cache.New(&cache.Config{
		Driver: cache.DriverType(cfg.Driver),
		Redis: func() *cache.RedisConfig {
			if cfg.Redis == nil {
				return nil
			}
			return &cache.RedisConfig{
				Addr:         cfg.Redis.Addr,
				Addrs:        cfg.Redis.Addrs,
				Mode:         cache.RedisMode(cfg.Redis.Mode),
				Username:     cfg.Redis.Username,
				Password:     cfg.Redis.Password,
				DB:           cfg.Redis.DB,
				PoolSize:     cfg.Redis.PoolSize,
				MinIdleConns: cfg.Redis.MinIdleConns,
				MaxRetries:   cfg.Redis.MaxRetries,
				DialTimeout:  cfg.Redis.DialTimeout,
				ReadTimeout:  cfg.Redis.ReadTimeout,
				WriteTimeout: cfg.Redis.WriteTimeout,
				MasterName:   cfg.Redis.MasterName,
			}
		}(),
		Memory: func() *cache.MemoryConfig {
			if cfg.Memory == nil {
				return nil
			}
			return &cache.MemoryConfig{
				DefaultExpiration: cfg.Memory.DefaultExpiration,
				CleanupInterval:   cfg.Memory.CleanupInterval,
				MaxEntries:        cfg.Memory.MaxEntries,
			}
		}(),
		Serializer: nil,
		KeyPrefix:  cfg.KeyPrefix,
		DefaultTTL: cfg.DefaultTTL,
	})

	if err != nil {
		return fmt.Errorf("cache 初始化失败：%v\n", err)
	}

	// 启用链路追踪装饰器（如果启用）
	if a.config.Tracing.Enabled {
		c = cache.NewTracing(c)
		a.logger.Info("Cache 链路追踪已启用")
	}

	a.cache = c
	return nil
}

// initJob 初始化任务调度器
func (a *Application) initJob() error {
	cfg := a.config.Job
	var s job.Storage
	if cfg.Storage.Driver == "gorm" && a.db != nil {
		gormStorage, err := storage.NewGormStorage(
			a.db,
			storage.WithTablePrefix(cfg.Storage.Gorm.TablePrefix),
			storage.WithJobTableName(cfg.Storage.Gorm.JobTableName),
			storage.WithRunTableName(cfg.Storage.Gorm.RunTableName),
		)
		if err != nil {
			return fmt.Errorf("初始化Job Gorm Storage 失败：%v\n", err)
		}
		s = gormStorage
	} else {
		s = storage.NewMemoryStorage()
	}
	scheduler := job.NewScheduler(s, &job.Config{
		Logger:               nil,
		ConcurrentRuns:       cfg.ConcurrentRuns,
		JobTimeout:           cfg.JobTimeout,
		RetryDelay:           cfg.RetryDelay,
		AutoStart:            cfg.AutoStart,
		EnableBatchUpdate:    cfg.EnableBatchUpdate,
		BatchSize:            cfg.BatchSize,
		BatchFlushInterval:   cfg.BatchFlushInterval,
		EnableCache:          cfg.EnableCache,
		CacheCapacity:        cfg.CacheCapacity,
		CacheTTL:             cfg.CacheTTL,
		CacheCleanupInterval: cfg.CacheCleanupInterval,
	})

	a.scheduler = scheduler
	return nil
}

// Close 优雅关闭所有组件（Engine → Scheduler → Cache → DB → Tracing → Logger）
// 供外部手动调用；若 Engine.Run() 已通过信号触发关机，则 Engine.Shutdown 内部会 no-op
func (a *Application) Close(ctx context.Context) error {
	var errs []error

	// 1. 关闭 HTTP 服务器
	if a.engine != nil {
		if err := a.engine.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("关闭 engine 失败：%w", err))
		}
	}

	// 2. 关闭其他组件
	if err := a.closeComponents(ctx); err != nil {
		errs = append(errs, err)
	}

	// 返回聚合错误
	if len(errs) > 0 {
		return fmt.Errorf("关闭应用时发生 %d 个错误：%v", len(errs), errs)
	}
	return nil
}

// closeComponents 关闭除 Engine 外的组件（Scheduler → Cache → DB → Tracing → Logger）
// Engine 由 qi 框架在 AfterShutdown 回调前已完成关闭，此处不再重复
func (a *Application) closeComponents(ctx context.Context) error {
	var errs []error

	// 1. 关闭调度器（停止接收新任务，等待运行中的任务完成）
	if a.scheduler != nil {
		if err := a.scheduler.Stop(ctx); err != nil {
			errs = append(errs, fmt.Errorf("关闭 scheduler 失败：%w", err))
			if a.logger != nil {
				a.logger.Error("关闭调度器失败", zap.Error(err))
			}
		} else if a.logger != nil {
			a.logger.Info("调度器已关闭")
		}
	}

	// 2. 关闭缓存连接
	if a.cache != nil {
		if err := a.cache.Close(); err != nil {
			errs = append(errs, fmt.Errorf("关闭 cache 失败：%w", err))
			if a.logger != nil {
				a.logger.Error("关闭缓存失败", zap.Error(err))
			}
		} else if a.logger != nil {
			a.logger.Info("缓存已关闭")
		}
	}

	// 3. 关闭数据库连接
	if a.db != nil {
		sqlDB, err := a.db.DB()
		if err != nil {
			errs = append(errs, fmt.Errorf("获取 db 实例失败：%w", err))
			if a.logger != nil {
				a.logger.Error("获取数据库实例失败", zap.Error(err))
			}
		} else {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("关闭 db 失败：%w", err))
				if a.logger != nil {
					a.logger.Error("关闭数据库失败", zap.Error(err))
				}
			} else if a.logger != nil {
				a.logger.Info("数据库已关闭")
			}
		}
	}

	// 4. 关闭链路追踪（刷新未发送的 span）
	if a.tracing != nil {
		if err := tracing.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("关闭 tracing 失败：%w", err))
			if a.logger != nil {
				a.logger.Error("关闭链路追踪失败", zap.Error(err))
			}
		} else if a.logger != nil {
			a.logger.Info("链路追踪已关闭")
		}
	}

	// 5. 同步日志缓冲区（最后执行，确保所有日志都被写入）
	if a.logger != nil {
		a.logger.Info("开始关闭应用组件")
		if err := a.logger.Sync(); err != nil {
			// 忽略 /dev/stdout 和 /dev/stderr 的 sync 错误（这是已知的无害错误）
			errs = append(errs, fmt.Errorf("同步 logger 失败：%w", err))
		}
	}

	// 返回聚合错误
	if len(errs) > 0 {
		return fmt.Errorf("关闭组件时发生 %d 个错误：%v", len(errs), errs)
	}
	return nil
}

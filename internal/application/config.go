package application

import "time"

// Config 应用配置
type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Tracing TracingConfig `mapstructure:"tracing"`
	Logger  LoggerConfig  `mapstructure:"logger"`
	Cache   CacheConfig   `mapstructure:"cache"`
	Orm     OrmConfig     `mapstructure:"orm"`
	Job     JobConfig     `mapstructure:"job"`
}

// ServerConfig Qi Engine 配置
type ServerConfig struct {
	Mode               string         `mapstructure:"mode"`
	Server             ServerHTTP     `mapstructure:"server"`
	Shutdown           ShutdownConfig `mapstructure:"shutdown"`
	TrustedProxies     []string       `mapstructure:"trusted_proxies"`
	MaxMultipartMemory int64          `mapstructure:"max_multipart_memory"`
	I18n               *I18nConfig    `mapstructure:"i18n"`
	OpenAPI            *OpenAPIConfig `mapstructure:"openapi"`
}

// ServerHTTP HTTP 服务器配置
type ServerHTTP struct {
	Addr           string        `mapstructure:"addr"`
	ReadTimeout    time.Duration `mapstructure:"read_timeout"`
	WriteTimeout   time.Duration `mapstructure:"write_timeout"`
	IdleTimeout    time.Duration `mapstructure:"idle_timeout"`
	MaxHeaderBytes int           `mapstructure:"max_header_bytes"`
}

// ShutdownConfig 关机配置
type ShutdownConfig struct {
	Timeout time.Duration `mapstructure:"timeout"`
}

// I18nConfig 国际化配置
type I18nConfig struct {
	DefaultLanguage string   `mapstructure:"default_language"`
	Languages       []string `mapstructure:"languages"`
	Dir             string   `mapstructure:"dir"`
	Pattern         string   `mapstructure:"pattern"`
	Lazy            bool     `mapstructure:"lazy"`
	VarLeft         string   `mapstructure:"var_left"`
	VarRight        string   `mapstructure:"var_right"`
}

// OpenAPIConfig OpenAPI 配置
type OpenAPIConfig struct {
	Title       string          `mapstructure:"title"`
	Version     string          `mapstructure:"version"`
	Description string          `mapstructure:"description"`
	Path        string          `mapstructure:"path"`
	SwaggerUI   string          `mapstructure:"swagger_ui"`
	Servers     []OpenAPIServer `mapstructure:"servers"`
}

// OpenAPIServer OpenAPI 服务器信息
type OpenAPIServer struct {
	URL         string `mapstructure:"url"`
	Description string `mapstructure:"description"`
}

// TracingConfig 链路追踪配置
type TracingConfig struct {
	Enabled            bool              `mapstructure:"enabled"`
	ServiceName        string            `mapstructure:"service_name"`
	ServiceVersion     string            `mapstructure:"service_version"`
	Environment        string            `mapstructure:"environment"`
	ExporterType       string            `mapstructure:"exporter_type"`
	ExporterEndpoint   string            `mapstructure:"exporter_endpoint"`
	ExporterHeaders    map[string]string `mapstructure:"exporter_headers"`
	Insecure           bool              `mapstructure:"insecure"`
	SamplingRate       float64           `mapstructure:"sampling_rate"`
	SamplingType       string            `mapstructure:"sampling_type"`
	ResourceAttributes map[string]string `mapstructure:"resource_attributes"`
	BatchTimeout       time.Duration     `mapstructure:"batch_timeout"`
	MaxExportBatchSize int               `mapstructure:"max_export_batch_size"`
	MaxQueueSize       int               `mapstructure:"max_queue_size"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level            string          `mapstructure:"level"`
	Format           string          `mapstructure:"format"`
	Console          bool            `mapstructure:"console"`
	File             string          `mapstructure:"file"`
	Rotate           *RotateConfig   `mapstructure:"rotate"`
	Sampling         *SamplingConfig `mapstructure:"sampling"`
	BufferSize       int             `mapstructure:"buffer_size"`
	EnableCaller     bool            `mapstructure:"enable_caller"`
	EnableStacktrace bool            `mapstructure:"enable_stacktrace"`
}

// RotateConfig 日志轮转配置
type RotateConfig struct {
	MaxSize    int  `mapstructure:"max_size"`
	MaxBackups int  `mapstructure:"max_backups"`
	MaxAge     int  `mapstructure:"max_age"`
	Compress   bool `mapstructure:"compress"`
}

// SamplingConfig 日志采样配置
type SamplingConfig struct {
	Initial    int `mapstructure:"initial"`
	Thereafter int `mapstructure:"thereafter"`
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Driver     string        `mapstructure:"driver"`
	KeyPrefix  string        `mapstructure:"key_prefix"`
	DefaultTTL time.Duration `mapstructure:"default_ttl"`
	Redis      *RedisConfig  `mapstructure:"redis"`
	Memory     *MemoryConfig `mapstructure:"memory"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Addr         string        `mapstructure:"addr"`
	Addrs        []string      `mapstructure:"addrs"`
	Mode         string        `mapstructure:"mode"`
	Username     string        `mapstructure:"username"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	MaxRetries   int           `mapstructure:"max_retries"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	MasterName   string        `mapstructure:"master_name"`
}

// MemoryConfig 内存缓存配置
type MemoryConfig struct {
	DefaultExpiration time.Duration `mapstructure:"default_expiration"`
	CleanupInterval   time.Duration `mapstructure:"cleanup_interval"`
	MaxEntries        int           `mapstructure:"max_entries"`
}

// OrmConfig ORM 配置
type OrmConfig struct {
	Type                   string                `mapstructure:"type"`
	DSN                    string                `mapstructure:"dsn"`
	MaxIdleConns           int                   `mapstructure:"max_idle_conns"`
	MaxOpenConns           int                   `mapstructure:"max_open_conns"`
	ConnMaxLifetime        time.Duration         `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime        time.Duration         `mapstructure:"conn_max_idle_time"`
	SkipDefaultTransaction bool                  `mapstructure:"skip_default_transaction"`
	PrepareStmt            bool                  `mapstructure:"prepare_stmt"`
	DisableAutomaticPing   bool                  `mapstructure:"disable_automatic_ping"`
	LogLevel               int                   `mapstructure:"log_level"`
	SlowThreshold          time.Duration         `mapstructure:"slow_threshold"`
	Colorful               bool                  `mapstructure:"colorful"`
	TablePrefix            string                `mapstructure:"table_prefix"`
	SingularTable          bool                  `mapstructure:"singular_table"`
	DryRun                 bool                  `mapstructure:"dry_run"`
	ReadWriteSplit         *ReadWriteSplitConfig `mapstructure:"read_write_split"`
}

// ReadWriteSplitConfig 读写分离配置
type ReadWriteSplitConfig struct {
	Sources []string `mapstructure:"sources"`
	Policy  string   `mapstructure:"policy"`
}

// JobConfig 定时任务配置
type JobConfig struct {
	ConcurrentRuns       int              `mapstructure:"concurrent_runs"`
	JobTimeout           time.Duration    `mapstructure:"job_timeout"`
	RetryDelay           time.Duration    `mapstructure:"retry_delay"`
	AutoStart            bool             `mapstructure:"auto_start"`
	EnableBatchUpdate    bool             `mapstructure:"enable_batch_update"`
	BatchSize            int              `mapstructure:"batch_size"`
	BatchFlushInterval   time.Duration    `mapstructure:"batch_flush_interval"`
	EnableCache          bool             `mapstructure:"enable_cache"`
	CacheCapacity        int              `mapstructure:"cache_capacity"`
	CacheTTL             time.Duration    `mapstructure:"cache_ttl"`
	CacheCleanupInterval time.Duration    `mapstructure:"cache_cleanup_interval"`
	Storage              JobStorageConfig `mapstructure:"storage"`
}

// JobStorageConfig 任务存储配置
type JobStorageConfig struct {
	Driver string               `mapstructure:"driver"` // memory/gorm
	Gorm   JobGormStorageConfig `mapstructure:"gorm"`
}

// JobGormStorageConfig GORM 存储配置
type JobGormStorageConfig struct {
	TablePrefix  string `mapstructure:"table_prefix"`
	JobTableName string `mapstructure:"job_table_name"`
	RunTableName string `mapstructure:"run_table_name"`
}

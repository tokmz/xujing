package rules

import (
	"fmt"

	"github.com/casbin/casbin/v3"
)

// Manager 是 Casbin 权限管理的统一接口，封装了策略的增删查及鉴权操作。
// 所有方法均线程安全（底层使用 casbin.SyncedEnforcer）。
type Manager interface {
	// Enforce 对 sub（主体）访问 obj（资源）执行 act（操作）进行鉴权。
	// 返回 true 表示允许，false 表示拒绝。
	Enforce(sub, obj, act string) (bool, error)

	// AddPolicy 添加一条 p 策略（角色权限规则），返回是否新增成功。
	AddPolicy(params ...string) (bool, error)
	// RemovePolicy 删除一条 p 策略，返回是否删除成功。
	RemovePolicy(params ...string) (bool, error)
	// GetPolicy 返回当前所有 p 策略列表。
	GetPolicy() ([][]string, error)

	// AddGroupingPolicy 添加一条 g 策略（用户→角色归属关系），返回是否新增成功。
	AddGroupingPolicy(params ...string) (bool, error)
	// RemoveGroupingPolicy 删除一条 g 策略，返回是否删除成功。
	RemoveGroupingPolicy(params ...string) (bool, error)

	// LoadPolicy 从存储后端重新加载所有策略到内存。
	LoadPolicy() error
	// SavePolicy 将内存中的策略持久化到存储后端。
	SavePolicy() error

	// Raw 返回底层的 casbin.SyncedEnforcer，用于访问本接口未暴露的高级功能。
	Raw() *casbin.SyncedEnforcer
}

// manager 是 Manager 接口的内部实现，持有线程安全的 Casbin enforcer。
type manager struct {
	enforcer *casbin.SyncedEnforcer
}

// New 根据 cfg 配置创建并初始化一个 Manager 实例。
// 构造过程依次完成：模型加载 → 适配器创建 → enforcer 初始化 → 策略加载。
// 任一步骤失败均返回错误，调用方拿到的 Manager 已处于就绪状态。
func New(cfg Config) (Manager, error) {
	m, err := loadModelFromConf(cfg)
	if err != nil {
		return nil, err
	}

	a, err := newAdapter(cfg)
	if err != nil {
		return nil, err
	}

	e, err := casbin.NewSyncedEnforcer(m, a)
	if err != nil {
		return nil, fmt.Errorf("create casbin enforcer: %w", err)
	}
	if err := e.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("load casbin policy: %w", err)
	}

	return &manager{enforcer: e}, nil
}

// Enforce 对请求三元组 (sub, obj, act) 执行权限校验。
func (m *manager) Enforce(sub, obj, act string) (bool, error) {
	ok, err := m.enforcer.Enforce(sub, obj, act)
	if err != nil {
		return false, fmt.Errorf("enforce policy: %w", err)
	}
	return ok, nil
}

// AddPolicy 添加一条 p 策略规则。
func (m *manager) AddPolicy(params ...string) (bool, error) {
	ok, err := m.enforcer.AddPolicy(stringsToInterfaces(params)...)
	if err != nil {
		return false, fmt.Errorf("add policy: %w", err)
	}
	return ok, nil
}

// RemovePolicy 删除一条 p 策略规则。
func (m *manager) RemovePolicy(params ...string) (bool, error) {
	ok, err := m.enforcer.RemovePolicy(stringsToInterfaces(params)...)
	if err != nil {
		return false, fmt.Errorf("remove policy: %w", err)
	}
	return ok, nil
}

// GetPolicy 返回内存中所有 p 策略规则。
func (m *manager) GetPolicy() ([][]string, error) {
	policies, err := m.enforcer.GetPolicy()
	if err != nil {
		return nil, fmt.Errorf("get policy: %w", err)
	}
	return policies, nil
}

// AddGroupingPolicy 添加一条 g 策略（用户→角色归属）。
func (m *manager) AddGroupingPolicy(params ...string) (bool, error) {
	ok, err := m.enforcer.AddGroupingPolicy(stringsToInterfaces(params)...)
	if err != nil {
		return false, fmt.Errorf("add grouping policy: %w", err)
	}
	return ok, nil
}

// RemoveGroupingPolicy 删除一条 g 策略（用户→角色归属）。
func (m *manager) RemoveGroupingPolicy(params ...string) (bool, error) {
	ok, err := m.enforcer.RemoveGroupingPolicy(stringsToInterfaces(params)...)
	if err != nil {
		return false, fmt.Errorf("remove grouping policy: %w", err)
	}
	return ok, nil
}

// LoadPolicy 从存储后端重新加载所有策略到内存。
func (m *manager) LoadPolicy() error {
	if err := m.enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("load policy: %w", err)
	}
	return nil
}

// SavePolicy 将内存中的策略持久化到存储后端。
func (m *manager) SavePolicy() error {
	if err := m.enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("save policy: %w", err)
	}
	return nil
}

// Raw 返回底层的 casbin.SyncedEnforcer，供需要高级操作的场景直接使用。
func (m *manager) Raw() *casbin.SyncedEnforcer {
	return m.enforcer
}

// stringsToInterfaces 将 []string 转换为 []any，
// 因为 Casbin v3 的策略方法接受 ...interface{} 参数。
func stringsToInterfaces(items []string) []any {
	res := make([]any, 0, len(items))
	for _, item := range items {
		res = append(res, item)
	}
	return res
}

# pkg/rules

`pkg/rules` 是一个面向业务接入的 Casbin 权限管理包，目标是让你在项目里快速完成：

- 用户 → 角色绑定（`g` 策略）
- 角色 → 资源权限配置（`p` 策略）
- 请求鉴权（`Enforce(sub, obj, act)`）

支持能力：

- **多模型加载**：`Model`（直接传对象）或 `ModelPath`（从文件加载）
- **多存储后端**：CSV 文件、GORM 数据库（`gorm-adapter/v3`）
- **统一管理接口**：策略增删、分组策略增删、策略加载/保存、底层 `Enforcer` 透出

---

## 1. 快速开始（推荐先跑通 CSV）

### 1.1 准备模型与策略

可直接复用仓库示例：

- 模型：`resources/casbin/rbac.conf`
- 策略：`resources/casbin/policy.csv`

### 1.2 初始化 Manager

```go
mgr, err := rules.New(rules.Config{
    Backend:   rules.BackendCSV,
    ModelPath: "resources/casbin/rbac.conf",
    CSV: rules.CSVConfig{
        PolicyPath: "resources/casbin/policy.csv",
    },
})
if err != nil {
    panic(err)
}
```

### 1.3 发起鉴权

```go
ok, err := mgr.Enforce("user:1", "/api/v1/orders", "GET")
if err != nil {
    panic(err)
}
if !ok {
    // 403
}
```

---

## 2. 业务接入最小闭环（推荐：业务表管理用户角色）

项目内已定义用户角色关联实体：

- `internal/entity/sys_user_role.go`（表名：`sys_user_role`）

在用户量较大场景，推荐：

- 用户 ↔ 角色：存业务表（`sys_user_role`）
- 角色 ↔ 资源权限：存 Casbin `p` 策略

这样可以避免把大量 `g, user, role` 关系全部加载进 Casbin。

### 步骤 A：给角色授权（p 策略）

```go
_, _ = mgr.AddPolicy("role:admin", "/api/v1/orders", "GET")
_, _ = mgr.AddPolicy("role:admin", "/api/v1/orders", "POST")
_ = mgr.SavePolicy()
```

### 步骤 B：用户角色从业务表查询

示例思路（伪代码）：

```go
// 从 sys_user_role 查出 user:1001 的角色列表
roles := []string{"role:admin", "role:auditor"}
```

### 步骤 C：按角色做鉴权（任一角色命中即放行）

```go
subRoles := []string{"role:admin", "role:auditor"}
obj := "/api/v1/orders"
act := "POST"

allowed := false
for _, role := range subRoles {
    ok, err := mgr.Enforce(role, obj, act)
    if err != nil {
        panic(err)
    }
    if ok {
        allowed = true
        break
    }
}

if !allowed {
    // 403
}
```

> 若你的规模较小，也可以直接把用户角色写入 Casbin `g` 策略（`AddGroupingPolicy("user:1001", "role:admin")`）。

---

## 3. GORM 后端接入（生产常用）

```go
db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
if err != nil {
    panic(err)
}

mgr, err := rules.New(rules.Config{
    Backend:   rules.BackendGorm,
    ModelPath: "resources/casbin/rbac.conf",
    Gorm: rules.GormConfig{
        DB: db,
        // TableName: "casbin_rule", // 可选
    },
})
if err != nil {
    panic(err)
}
```

> 说明：示例用 SQLite in-memory，实际生产可替换为 MySQL/PostgreSQL 等 GORM 支持的数据库。

---

## 4. 用已构建模型对象初始化

```go
mm, err := model.NewModelFromFile("resources/casbin/rbac.conf")
if err != nil {
    panic(err)
}

mgr, err := rules.New(rules.Config{
    Backend: rules.BackendCSV,
    Model:   mm,
    CSV: rules.CSVConfig{
        PolicyPath: "resources/casbin/policy.csv",
    },
})
if err != nil {
    panic(err)
}
_ = mgr
```

---

## 5. 全局实例（可选）

适合中小项目快速接入：

```go
rules.SetGlobal(mgr)

g := rules.Global()
ok, _ := g.Enforce("user:1", "/api/v1/users", "GET")
_ = ok
```

---

## 6. 配置约束与错误语义

### 模型配置约束

- `Model` 与 `ModelPath` **必须二选一**，且只能设置一个。

错误：

- `ErrInvalidModelConfig`

### 后端配置约束

- `BackendCSV`：`CSV.PolicyPath` 必填。
- `BackendGorm`：`Gorm.DB` 必填。

错误：

- `ErrInvalidBackendConfig`
- `ErrMissingPolicyPath`
- `ErrMissingDB`

---

## 7. 对外 API

```go
type Manager interface {
    Enforce(sub, obj, act string) (bool, error)
    AddPolicy(params ...string) (bool, error)
    RemovePolicy(params ...string) (bool, error)
    GetPolicy() ([][]string, error)
    AddGroupingPolicy(params ...string) (bool, error)
    RemoveGroupingPolicy(params ...string) (bool, error)
    LoadPolicy() error
    SavePolicy() error
    Raw() *casbin.SyncedEnforcer
}

func New(cfg Config) (Manager, error)
```

---

## 8. 与 Web/API 中间件集成建议

推荐在鉴权中间件里把请求信息映射为 Casbin 三元组：

- `sub`：当前登录用户标识（如 `user:1001`）
- `obj`：请求路径（如 `/api/v1/orders`）
- `act`：HTTP 方法（如 `GET`/`POST`）

伪代码：

```go
sub := currentUserIDFromToken(ctx)    // "user:1001"
obj := ctx.Request.URL.Path            // "/api/v1/orders"
act := ctx.Request.Method              // "GET"

ok, err := mgr.Enforce(sub, obj, act)
if err != nil {
    // 500
}
if !ok {
    // 403
}
```

---

## 9. 测试与验证

```bash
go test ./pkg/rules/...
```

如需全仓验证：

```bash
go test ./...
go vet ./...
```

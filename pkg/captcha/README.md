# captcha

`pkg/captcha` 基于 `github.com/wenlng/go-captcha/v2` 做统一封装，支持运行时动态切换验证码类型和配置。

## 支持类型

- `click`：点选验证码，支持 `text` / `shape`
- `slide`：滑块验证码，支持 `basic` / `drag_drop`
- `rotate`：旋转验证码

## 统一接口

```go
mgr, err := captcha.New(cfg)
if err != nil {
    return err
}
defer mgr.Close() // 关闭管理器，停止后台清理协程

challenge, err := mgr.Generate()
if err != nil {
    return err
}

ok, err := mgr.Verify(captcha.VerifyRequest{
    ID: challenge.ID,
    SlidePoint: &captcha.Point{X: 120, Y: 40},
})
```

## Context 支持

所有核心方法都支持 context，用于超时控制和取消操作：

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// 带 context 的生成
challenge, err := mgr.GenerateWithContext(ctx)

// 带 context 的验证
ok, err := mgr.VerifyWithContext(ctx, captcha.VerifyRequest{
    ID: challenge.ID,
    ClickPoints: points,
})

// 带 context 的刷新
newChallenge, err := mgr.RefreshWithContext(ctx, challenge.ID)
```

## 后台清理

管理器支持后台自动清理过期验证码，减少内存占用：

```go
cfg := captcha.Config{
    Type: captcha.TypeClick,
    Expiration: 5 * time.Minute,
    CleanupInterval: 1 * time.Minute, // 每分钟清理一次过期条目
    // CleanupInterval: 0,              // 设置为 0 禁用后台清理
    Click: captcha.ClickConfig{
        // ...
    },
}

mgr, _ := captcha.New(cfg)
defer mgr.Close() // 必须调用 Close 停止后台协程
```

## 动态切换类型

```go
if err := mgr.SetConfig(newCfg); err != nil {
    return err
}

challenge, err := mgr.Generate()
```

## 文本字符源辅助

```go
cfg := captcha.Config{
    Type: captcha.TypeClick,
    Click: captcha.ClickConfig{
        Mode:        captcha.ClickModeText,
        Chars:       captcha.ChineseChars(),
        Backgrounds: backgrounds,
        Fonts:       fonts,
    },
}
```

- `captcha.NumericChars()`：纯数字字符集
- `captcha.AlphaNumericChars()`：去歧义字母数字字符集
- `captcha.ChineseChars()`：扩展常用中文字符集

## 干扰参数示例

```go
cfg.Click.RangeThumbBgColors = []string{"#F5F5F5", "#E8E8E8"}
cfg.Click.ThumbBgDistort = captcha.DistortLevel2
cfg.Click.ThumbBgCirclesNum = 6
cfg.Click.ThumbBgSlimLineNum = 4
cfg.Slide.ImageAlpha = 0.85
cfg.Rotate.ThumbImageAlpha = 0.85
```

## 结果说明

- `MasterImage`：主图
- `ThumbImage`：点选/旋转辅助图
- `TileImage`：滑块拼图块
- `Prompts`：点选验证码的提示内容

## 说明

- `Verify` 成功后会删除对应验证码，避免重复使用
- `Verify` 失败会增加尝试次数，超过 `MaxAttempts`（默认 5 次）后自动删除验证码并返回 `ErrTooManyAttempts`
- `Refresh(id)` 会校验旧验证码存在后生成新验证码，并删除旧验证码
- 资源图片、字体由业务侧注入，便于动态替换素材

## 配置参数

### 通用配置

- `Type`：验证码类型（`TypeClick` / `TypeSlide` / `TypeRotate`）
- `Expiration`：验证码过期时间，默认 5 分钟
- `MaxEntries`：内存中最多保存的验证码数量，默认 10000
- `MaxAttempts`：每个验证码允许的最大验证尝试次数，默认 5 次
- `CleanupInterval`：后台清理过期条目的间隔，默认 1 分钟，设置为 0 禁用后台清理

### 安全建议

1. **速率限制**：建议在 API 层使用中间件限制验证码生成和验证的请求频率
2. **尝试次数**：`MaxAttempts` 已内置，防止暴力破解
3. **过期时间**：根据业务场景调整 `Expiration`，建议 3-10 分钟
4. **容量控制**：`MaxEntries` 防止内存溢出，根据并发量调整
5. **后台清理**：启用 `CleanupInterval` 可自动清理过期条目，减少内存占用
6. **优雅关闭**：使用 `defer mgr.Close()` 确保后台协程正确停止

### 性能优化

- **禁用后台清理**：如果验证码生成频率很高，过期条目会在访问时被动清理，可以设置 `CleanupInterval: 0` 节省协程开销
- **调整清理间隔**：根据 `Expiration` 和内存压力调整 `CleanupInterval`，建议设置为 `Expiration / 5`
- **Context 超时**：使用 `*WithContext` 方法配合合理的超时时间，防止请求堆积

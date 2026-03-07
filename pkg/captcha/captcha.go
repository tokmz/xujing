package captcha

import (
	"image/color"
	"time"

	"github.com/mojocn/base64Captcha"
)

// Captcha 验证码接口
type Captcha interface {
	// Generate 生成验证码，返回验证码ID和base64图片
	Generate() (id string, b64s string, err error)
	// GenerateWithAnswer 生成验证码（带答案，仅用于测试）
	GenerateWithAnswer() (id string, b64s string, answer string, err error)
	// Verify 验证验证码
	Verify(id string, answer string, clear bool) bool
}

// Config 验证码配置
type Config struct {
	// 验证码类型：digit(数字), audio(音频), string(字符串), math(数学), chinese(中文)
	Type string
	// 图片宽度
	Width int
	// 图片高度
	Height int
	// 验证码长度
	Length int
	// 过期时间
	Expiration time.Duration
	// 最大存储数量（内存存储时有效）
	MaxEntries int
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		Type:       "digit",
		Width:      240,
		Height:     80,
		Length:     4,
		Expiration: 5 * time.Minute,
		MaxEntries: 10000,
	}
}

// captchaImpl 验证码实现
type captchaImpl struct {
	driver base64Captcha.Driver
	store  base64Captcha.Store
}

// New 创建验证码实例
func New(cfg *Config) Captcha {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// 创建存储
	store := base64Captcha.NewMemoryStore(cfg.MaxEntries, cfg.Expiration)

	// 创建驱动
	var driver base64Captcha.Driver
	switch cfg.Type {
	case "audio":
		driver = base64Captcha.NewDriverAudio(cfg.Length, "zh")
	case "string":
		driver = newStringDriver(cfg)
	case "math":
		driver = newMathDriver(cfg)
	case "chinese":
		driver = newChineseDriver(cfg)
	case "digit":
		fallthrough
	default:
		driver = newDigitDriver(cfg)
	}

	return &captchaImpl{
		driver: driver,
		store:  store,
	}
}

// Generate 生成验证码
func (c *captchaImpl) Generate() (string, string, error) {
	captcha := base64Captcha.NewCaptcha(c.driver, c.store)
	id, b64s, _, err := captcha.Generate()
	return id, b64s, err
}

// GenerateWithAnswer 生成验证码（带答案，仅用于测试）
func (c *captchaImpl) GenerateWithAnswer() (string, string, string, error) {
	captcha := base64Captcha.NewCaptcha(c.driver, c.store)
	return captcha.Generate()
}

// Verify 验证验证码
func (c *captchaImpl) Verify(id string, answer string, clear bool) bool {
	return c.store.Verify(id, answer, clear)
}

// newDigitDriver 创建数字验证码驱动
func newDigitDriver(cfg *Config) *base64Captcha.DriverDigit {
	return &base64Captcha.DriverDigit{
		Height:   cfg.Height,
		Width:    cfg.Width,
		Length:   cfg.Length,
		MaxSkew:  0.7,
		DotCount: 80,
	}
}

// newStringDriver 创建字符串验证码驱动
func newStringDriver(cfg *Config) *base64Captcha.DriverString {
	return &base64Captcha.DriverString{
		Height:          cfg.Height,
		Width:           cfg.Width,
		NoiseCount:      0,
		ShowLineOptions: base64Captcha.OptionShowHollowLine | base64Captcha.OptionShowSlimeLine,
		Length:          cfg.Length,
		Source:          "abcdefghijklmnopqrstuvwxyz0123456789",
		BgColor: &color.RGBA{
			R: 240,
			G: 240,
			B: 246,
			A: 246,
		},
		Fonts: []string{"wqy-microhei.ttc"},
	}
}

// newMathDriver 创建数学验证码驱动
func newMathDriver(cfg *Config) *base64Captcha.DriverMath {
	return &base64Captcha.DriverMath{
		Height:          cfg.Height,
		Width:           cfg.Width,
		NoiseCount:      0,
		ShowLineOptions: base64Captcha.OptionShowHollowLine | base64Captcha.OptionShowSlimeLine,
		BgColor: &color.RGBA{
			R: 240,
			G: 240,
			B: 246,
			A: 246,
		},
		Fonts: []string{"wqy-microhei.ttc"},
	}
}

// newChineseDriver 创建中文验证码驱动
func newChineseDriver(cfg *Config) *base64Captcha.DriverChinese {
	return &base64Captcha.DriverChinese{
		Height:          cfg.Height,
		Width:           cfg.Width,
		NoiseCount:      0,
		ShowLineOptions: base64Captcha.OptionShowHollowLine | base64Captcha.OptionShowSlimeLine,
		Length:          cfg.Length,
		Source:          "设想,你在,处理,消费者,的音,频输,出音,频可,能无,论什,么都,没有,任何,输出,或者,它可,能是,单声道,立体声,或是,环绕立,体声的,,不想要,的值",
		BgColor: &color.RGBA{
			R: 240,
			G: 240,
			B: 246,
			A: 246,
		},
		Fonts: []string{"wqy-microhei.ttc"},
	}
}

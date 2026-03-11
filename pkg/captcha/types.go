package captcha

import (
	"context"
	"image"
	"time"

	"github.com/golang/freetype/truetype"
)

// Type 表示验证码类型。
type Type string

const (
	TypeClick  Type = "click"
	TypeSlide  Type = "slide"
	TypeRotate Type = "rotate"
)

// ClickMode 表示点选验证码模式。
type ClickMode string

const (
	ClickModeText  ClickMode = "text"
	ClickModeShape ClickMode = "shape"
)

// SlideMode 表示滑块验证码模式。
type SlideMode string

const (
	SlideModeBasic    SlideMode = "basic"
	SlideModeDragDrop SlideMode = "drag_drop"
)

// DistortLevel 表示缩略图背景扰动等级。
type DistortLevel int

const (
	DistortNone   DistortLevel = 0
	DistortLevel1 DistortLevel = 1
	DistortLevel2 DistortLevel = 2
	DistortLevel3 DistortLevel = 3
	DistortLevel4 DistortLevel = 4
	DistortLevel5 DistortLevel = 5
)

// DeadZoneDirection 表示滑块禁区方向。
type DeadZoneDirection int

const (
	DeadZoneLeft DeadZoneDirection = iota
	DeadZoneRight
	DeadZoneTop
	DeadZoneBottom
)

// Point 表示前端提交的坐标。
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Size 表示宽高配置。
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Range 表示随机范围配置。
type Range struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Challenge 是统一的验证码生成结果。
type Challenge struct {
	ID          string    `json:"id"`
	Type        Type      `json:"type"`
	MasterImage string    `json:"master_image,omitempty"`
	ThumbImage  string    `json:"thumb_image,omitempty"`
	TileImage   string    `json:"tile_image,omitempty"`
	Prompts     []string  `json:"prompts,omitempty"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// VerifyRequest 是统一的验证码校验输入。
type VerifyRequest struct {
	ID          string  `json:"id"`
	ClickPoints []Point `json:"click_points,omitempty"`
	SlidePoint  *Point  `json:"slide_point,omitempty"`
	RotateAngle *int    `json:"rotate_angle,omitempty"`
}

// Config 是验证码管理器的顶层配置。
type Config struct {
	Type            Type
	Expiration      time.Duration
	MaxEntries      int
	MaxAttempts     int           // 每个挑战允许的最大验证尝试次数，默认 5 次
	CleanupInterval time.Duration // 后台清理过期条目的间隔，0 表示禁用后台清理，默认 1 分钟
	Click           ClickConfig
	Slide           SlideConfig
	Rotate          RotateConfig
}

// ClickConfig 是点选验证码配置。
type ClickConfig struct {
	Mode               ClickMode
	ImageSize          Size
	ThumbImageSize     Size
	RangeLen           Range
	RangeAnglePos      []Range
	RangeVerifyLen     Range
	DisabledVerifyLen  bool
	RangeSize          Range
	RangeColors        []string
	DisplayShadow      bool
	ShadowColor        string
	ShadowPoint        *Point
	ImageAlpha         float32
	RangeThumbSize     Range
	RangeThumbColors   []string
	RangeThumbBgColors []string
	ThumbBgDistort     DistortLevel
	ThumbBgCirclesNum  int
	ThumbBgSlimLineNum int
	ThumbNonDeform     bool
	ThumbDisturbAlpha  float32
	VerifyPadding      int
	Chars              []string
	Shapes             map[string]image.Image
	Fonts              []*truetype.Font
	Backgrounds        []image.Image
	ThumbBackgrounds   []image.Image
	UseOriginalColor   bool
}

// SlideGraphImage 是滑块拼图资源。
type SlideGraphImage struct {
	OverlayImage image.Image
	ShadowImage  image.Image
	MaskImage    image.Image
}

// SlideConfig 是滑块验证码配置。
type SlideConfig struct {
	Mode                 SlideMode
	ImageSize            Size
	ImageAlpha           float32
	RangeGraphSize       Range
	RangeGraphAnglePos   []Range
	DeadZoneDirections   []DeadZoneDirection
	GenGraphNumber       int
	EnableVerticalRandom bool
	VerifyPadding        int
	Backgrounds          []image.Image
	GraphImages          []SlideGraphImage
}

// RotateConfig 是旋转验证码配置。
type RotateConfig struct {
	ImageSquareSize       int
	RangeAnglePos         []Range
	ThumbImageSquareSizes []int
	ThumbImageAlpha       float32
	VerifyPadding         int
	Images                []image.Image
}

// Manager 是验证码领域核心能力边界。
type Manager interface {
	Generate() (Challenge, error)
	GenerateWithContext(ctx context.Context) (Challenge, error)
	Verify(req VerifyRequest) (bool, error)
	VerifyWithContext(ctx context.Context, req VerifyRequest) (bool, error)
	Refresh(id string) (Challenge, error)
	RefreshWithContext(ctx context.Context, id string) (Challenge, error)
	SetConfig(cfg Config) error
	Config() Config
	Close() error // 关闭管理器，停止后台清理协程
}

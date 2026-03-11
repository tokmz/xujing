package captcha

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"time"

	"github.com/golang/freetype/truetype"

	gocaptcha "github.com/wenlng/go-captcha/v2"
	"github.com/wenlng/go-captcha/v2/base/option"
	"github.com/wenlng/go-captcha/v2/click"
	"github.com/wenlng/go-captcha/v2/rotate"
	"github.com/wenlng/go-captcha/v2/slide"
)

const (
	defaultExpiration      = 5 * time.Minute
	defaultMaxEntries      = 10000
	defaultMaxAttempts     = 5
	defaultCleanupInterval = 1 * time.Minute
	defaultClickPadding    = 12
	defaultSlidePadding    = 8
	defaultRotatePadding   = 12
)

var (
	ErrChallengeIDRequired = errors.New("captcha challenge id is required")
	ErrChallengeNotFound   = errors.New("captcha challenge not found")
	ErrInvalidConfig       = errors.New("invalid captcha config")
	ErrVerifyPayload       = errors.New("invalid captcha verify payload")
	ErrTooManyAttempts     = errors.New("captcha verification attempts exceeded")
)

type manager struct {
	mu      sync.RWMutex
	config  Config
	store   *memoryStore
	closeCh chan struct{}
	closeWg sync.WaitGroup
}

// New 根据配置创建验证码管理器。
func New(cfg Config) (Manager, error) {
	normalized, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}
	m := &manager{
		config:  normalized,
		store:   newMemoryStore(normalized.MaxEntries, normalized.MaxAttempts),
		closeCh: make(chan struct{}),
	}

	// 启动后台清理协程（如果配置了清理间隔）
	if normalized.CleanupInterval > 0 {
		m.closeWg.Add(1)
		go m.cleanupLoop()
	}

	return m, nil
}

func (m *manager) Generate() (Challenge, error) {
	return m.GenerateWithContext(context.Background())
}

func (m *manager) GenerateWithContext(ctx context.Context) (Challenge, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return Challenge{}, ctx.Err()
	default:
	}

	cfg := m.Config()
	challenge, state, err := generateChallenge(cfg)
	if err != nil {
		return Challenge{}, err
	}
	m.store.save(challenge.ID, state)
	return challenge, nil
}

func (m *manager) Verify(req VerifyRequest) (bool, error) {
	return m.VerifyWithContext(context.Background(), req)
}

func (m *manager) VerifyWithContext(ctx context.Context, req VerifyRequest) (bool, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	default:
	}

	id := strings.TrimSpace(req.ID)
	if id == "" {
		return false, ErrChallengeIDRequired
	}
	found, ok, err := m.store.verifyAndDeleteOnSuccess(id, func(state challengeState) (bool, error) {
		return verifyState(state, req)
	})
	if !found {
		return false, ErrChallengeNotFound
	}
	if err != nil {
		return false, err
	}
	return ok, nil
}

func (m *manager) Refresh(id string) (Challenge, error) {
	return m.RefreshWithContext(context.Background(), id)
}

func (m *manager) RefreshWithContext(ctx context.Context, id string) (Challenge, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return Challenge{}, ctx.Err()
	default:
	}

	id = strings.TrimSpace(id)
	if id == "" {
		return Challenge{}, ErrChallengeIDRequired
	}
	if _, ok := m.store.load(id); !ok {
		return Challenge{}, ErrChallengeNotFound
	}
	cfg := m.Config()
	challenge, state, err := generateChallenge(cfg)
	if err != nil {
		return Challenge{}, err
	}
	if !m.store.replace(id, challenge.ID, state) {
		return Challenge{}, ErrChallengeNotFound
	}
	return challenge, nil
}

func (m *manager) SetConfig(cfg Config) error {
	normalized, err := normalizeConfig(cfg)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.config = normalized
	m.mu.Unlock()
	m.store.setMaxEntries(normalized.MaxEntries)
	return nil
}

func (m *manager) Config() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneConfig(m.config)
}

func (m *manager) Close() error {
	close(m.closeCh)
	m.closeWg.Wait()
	return nil
}

func (m *manager) cleanupLoop() {
	defer m.closeWg.Done()

	cfg := m.Config()
	ticker := time.NewTicker(cfg.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.closeCh:
			return
		case <-ticker.C:
			m.store.cleanup()
		}
	}
}

func generateChallenge(cfg Config) (Challenge, challengeState, error) {
	id, err := newChallengeID()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("generate captcha id: %w", err)
	}
	now := time.Now()
	expiresAt := now.Add(cfg.Expiration)

	switch cfg.Type {
	case TypeClick:
		return generateClickChallenge(id, cfg, now, expiresAt)
	case TypeSlide:
		return generateSlideChallenge(id, cfg, now, expiresAt)
	case TypeRotate:
		return generateRotateChallenge(id, cfg, now, expiresAt)
	default:
		return Challenge{}, challengeState{}, fmt.Errorf("%w: unsupported captcha type %q", ErrInvalidConfig, cfg.Type)
	}
}

func generateClickChallenge(id string, cfg Config, now, expiresAt time.Time) (Challenge, challengeState, error) {
	builder := gocaptcha.NewClickBuilder(buildClickOptions(cfg.Click)...)
	builder.SetResources(buildClickResources(cfg.Click)...)

	var capt click.Captcha
	switch cfg.Click.Mode {
	case ClickModeShape:
		capt = builder.MakeShape()
	default:
		capt = builder.Make()
	}

	data, err := capt.Generate()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("generate click captcha: %w", err)
	}

	masterImage, err := data.GetMasterImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode click master image: %w", err)
	}
	thumbImage, err := data.GetThumbImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode click thumb image: %w", err)
	}

	dotsMap := data.GetData()
	targets := make([]clickTarget, 0, len(dotsMap))
	prompts := make([]string, 0, len(dotsMap))
	for i := 0; i < len(dotsMap); i++ {
		dot := dotsMap[i]
		targets = append(targets, clickTarget{X: dot.X, Y: dot.Y, Width: dot.Width, Height: dot.Height})
		prompt := dot.Text
		if prompt == "" {
			prompt = dot.Shape
		}
		prompts = append(prompts, prompt)
	}

	return Challenge{
			ID:          id,
			Type:        TypeClick,
			MasterImage: masterImage,
			ThumbImage:  thumbImage,
			Prompts:     prompts,
			ExpiresAt:   expiresAt,
		}, challengeState{
			Type:          TypeClick,
			Prompts:       append([]string(nil), prompts...),
			ClickTargets:  targets,
			VerifyPadding: cfg.Click.VerifyPadding,
			CreatedAt:     now,
			ExpiresAt:     expiresAt,
		}, nil
}

func generateSlideChallenge(id string, cfg Config, now, expiresAt time.Time) (Challenge, challengeState, error) {
	builder := gocaptcha.NewSlideBuilder(buildSlideOptions(cfg.Slide)...)
	builder.SetResources(buildSlideResources(cfg.Slide)...)

	var capt slide.Captcha
	switch cfg.Slide.Mode {
	case SlideModeDragDrop:
		capt = builder.MakeDragDrop()
	default:
		capt = builder.Make()
	}

	data, err := capt.Generate()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("generate slide captcha: %w", err)
	}

	masterImage, err := data.GetMasterImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode slide master image: %w", err)
	}
	tileImage, err := data.GetTileImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode slide tile image: %w", err)
	}
	block := data.GetData()

	return Challenge{
			ID:          id,
			Type:        TypeSlide,
			MasterImage: masterImage,
			TileImage:   tileImage,
			ExpiresAt:   expiresAt,
		}, challengeState{
			Type:          TypeSlide,
			SlideTarget:   &Point{X: block.DX, Y: block.DY},
			VerifyPadding: cfg.Slide.VerifyPadding,
			CreatedAt:     now,
			ExpiresAt:     expiresAt,
		}, nil
}

func generateRotateChallenge(id string, cfg Config, now, expiresAt time.Time) (Challenge, challengeState, error) {
	builder := gocaptcha.NewRotateBuilder(buildRotateOptions(cfg.Rotate)...)
	builder.SetResources(buildRotateResources(cfg.Rotate)...)
	capt := builder.Make()

	data, err := capt.Generate()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("generate rotate captcha: %w", err)
	}
	masterImage, err := data.GetMasterImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode rotate master image: %w", err)
	}
	thumbImage, err := data.GetThumbImage().ToBase64()
	if err != nil {
		return Challenge{}, challengeState{}, fmt.Errorf("encode rotate thumb image: %w", err)
	}
	block := data.GetData()

	return Challenge{
			ID:          id,
			Type:        TypeRotate,
			MasterImage: masterImage,
			ThumbImage:  thumbImage,
			ExpiresAt:   expiresAt,
		}, challengeState{
			Type:          TypeRotate,
			RotateTarget:  block.Angle,
			VerifyPadding: cfg.Rotate.VerifyPadding,
			CreatedAt:     now,
			ExpiresAt:     expiresAt,
		}, nil
}

func verifyState(state challengeState, req VerifyRequest) (bool, error) {
	switch state.Type {
	case TypeClick:
		if len(state.ClickTargets) == 0 || len(req.ClickPoints) != len(state.ClickTargets) {
			return false, ErrVerifyPayload
		}
		for i, point := range req.ClickPoints {
			target := state.ClickTargets[i]
			if !click.Validate(point.X, point.Y, target.X, target.Y, target.Width, target.Height, state.VerifyPadding) {
				return false, nil
			}
		}
		return true, nil
	case TypeSlide:
		if req.SlidePoint == nil || state.SlideTarget == nil {
			return false, ErrVerifyPayload
		}
		return slide.Validate(req.SlidePoint.X, req.SlidePoint.Y, state.SlideTarget.X, state.SlideTarget.Y, state.VerifyPadding), nil
	case TypeRotate:
		if req.RotateAngle == nil {
			return false, ErrVerifyPayload
		}
		return rotate.Validate(*req.RotateAngle, state.RotateTarget, state.VerifyPadding), nil
	default:
		return false, ErrInvalidConfig
	}
}

func buildClickOptions(cfg ClickConfig) []click.Option {
	opts := make([]click.Option, 0, 18)
	if cfg.ImageSize.Width > 0 && cfg.ImageSize.Height > 0 {
		opts = append(opts, click.WithImageSize(option.Size{Width: cfg.ImageSize.Width, Height: cfg.ImageSize.Height}))
	}
	if cfg.ThumbImageSize.Width > 0 && cfg.ThumbImageSize.Height > 0 {
		opts = append(opts, click.WithRangeThumbImageSize(option.Size{Width: cfg.ThumbImageSize.Width, Height: cfg.ThumbImageSize.Height}))
	}
	if cfg.RangeLen.Min > 0 || cfg.RangeLen.Max > 0 {
		opts = append(opts, click.WithRangeLen(option.RangeVal{Min: cfg.RangeLen.Min, Max: cfg.RangeLen.Max}))
	}
	if len(cfg.RangeAnglePos) > 0 {
		ranges := make([]option.RangeVal, 0, len(cfg.RangeAnglePos))
		for _, item := range cfg.RangeAnglePos {
			ranges = append(ranges, option.RangeVal{Min: item.Min, Max: item.Max})
		}
		opts = append(opts, click.WithRangeAnglePos(ranges))
	}
	if cfg.RangeVerifyLen.Min > 0 || cfg.RangeVerifyLen.Max > 0 {
		opts = append(opts, click.WithRangeVerifyLen(option.RangeVal{Min: cfg.RangeVerifyLen.Min, Max: cfg.RangeVerifyLen.Max}))
	}
	if cfg.DisabledVerifyLen {
		opts = append(opts, click.WithDisabledRangeVerifyLen(true))
	}
	if cfg.RangeSize.Min > 0 || cfg.RangeSize.Max > 0 {
		opts = append(opts, click.WithRangeSize(option.RangeVal{Min: cfg.RangeSize.Min, Max: cfg.RangeSize.Max}))
	}
	if len(cfg.RangeColors) > 0 {
		opts = append(opts, click.WithRangeColors(cfg.RangeColors))
	}
	if cfg.DisplayShadow {
		opts = append(opts, click.WithDisplayShadow(true))
	}
	if cfg.ShadowColor != "" {
		opts = append(opts, click.WithShadowColor(cfg.ShadowColor))
	}
	if cfg.ShadowPoint != nil {
		opts = append(opts, click.WithShadowPoint(option.Point{X: cfg.ShadowPoint.X, Y: cfg.ShadowPoint.Y}))
	}
	if cfg.ImageAlpha > 0 {
		opts = append(opts, click.WithImageAlpha(cfg.ImageAlpha))
	}
	if cfg.RangeThumbSize.Min > 0 || cfg.RangeThumbSize.Max > 0 {
		opts = append(opts, click.WithRangeThumbSize(option.RangeVal{Min: cfg.RangeThumbSize.Min, Max: cfg.RangeThumbSize.Max}))
	}
	if len(cfg.RangeThumbColors) > 0 {
		opts = append(opts, click.WithRangeThumbColors(cfg.RangeThumbColors))
	}
	if len(cfg.RangeThumbBgColors) > 0 {
		opts = append(opts, click.WithRangeThumbBgColors(cfg.RangeThumbBgColors))
	}
	if cfg.ThumbBgDistort > 0 {
		opts = append(opts, click.WithRangeThumbBgDistort(int(cfg.ThumbBgDistort)))
	}
	if cfg.ThumbBgCirclesNum > 0 {
		opts = append(opts, click.WithRangeThumbBgCirclesNum(cfg.ThumbBgCirclesNum))
	}
	if cfg.ThumbBgSlimLineNum > 0 {
		opts = append(opts, click.WithRangeThumbBgSlimLineNum(cfg.ThumbBgSlimLineNum))
	}
	if cfg.ThumbNonDeform {
		opts = append(opts, click.WithIsThumbNonDeformAbility(true))
	}
	if cfg.ThumbDisturbAlpha > 0 {
		opts = append(opts, click.WithThumbDisturbAlpha(cfg.ThumbDisturbAlpha))
	}
	if cfg.UseOriginalColor {
		opts = append(opts, click.WithUseShapeOriginalColor(true))
	}
	return opts
}

func buildClickResources(cfg ClickConfig) []click.Resource {
	resources := make([]click.Resource, 0, 5)
	if len(cfg.Chars) > 0 {
		resources = append(resources, click.WithChars(cfg.Chars))
	}
	if len(cfg.Shapes) > 0 {
		resources = append(resources, click.WithShapes(cfg.Shapes))
	}
	if len(cfg.Fonts) > 0 {
		resources = append(resources, click.WithFonts(cfg.Fonts))
	}
	if len(cfg.Backgrounds) > 0 {
		resources = append(resources, click.WithBackgrounds(cfg.Backgrounds))
	}
	if len(cfg.ThumbBackgrounds) > 0 {
		resources = append(resources, click.WithThumbBackgrounds(cfg.ThumbBackgrounds))
	}
	return resources
}

func buildSlideOptions(cfg SlideConfig) []slide.Option {
	opts := make([]slide.Option, 0, 8)
	if cfg.ImageSize.Width > 0 && cfg.ImageSize.Height > 0 {
		opts = append(opts, slide.WithImageSize(option.Size{Width: cfg.ImageSize.Width, Height: cfg.ImageSize.Height}))
	}
	if cfg.ImageAlpha > 0 {
		opts = append(opts, slide.WithImageAlpha(cfg.ImageAlpha))
	}
	if cfg.RangeGraphSize.Min > 0 || cfg.RangeGraphSize.Max > 0 {
		opts = append(opts, slide.WithRangeGraphSize(option.RangeVal{Min: cfg.RangeGraphSize.Min, Max: cfg.RangeGraphSize.Max}))
	}
	if len(cfg.RangeGraphAnglePos) > 0 {
		ranges := make([]option.RangeVal, 0, len(cfg.RangeGraphAnglePos))
		for _, item := range cfg.RangeGraphAnglePos {
			ranges = append(ranges, option.RangeVal{Min: item.Min, Max: item.Max})
		}
		opts = append(opts, slide.WithRangeGraphAnglePos(ranges))
	}
	if len(cfg.DeadZoneDirections) > 0 {
		directions := make([]slide.DeadZoneDirectionType, 0, len(cfg.DeadZoneDirections))
		for _, item := range cfg.DeadZoneDirections {
			directions = append(directions, slide.DeadZoneDirectionType(item))
		}
		opts = append(opts, slide.WithRangeDeadZoneDirections(directions))
	}
	if cfg.GenGraphNumber > 0 {
		opts = append(opts, slide.WithGenGraphNumber(cfg.GenGraphNumber))
	}
	if cfg.EnableVerticalRandom {
		opts = append(opts, slide.WithEnableGraphVerticalRandom(true))
	}
	return opts
}

func buildSlideResources(cfg SlideConfig) []slide.Resource {
	resources := make([]slide.Resource, 0, 2)
	if len(cfg.Backgrounds) > 0 {
		resources = append(resources, slide.WithBackgrounds(cfg.Backgrounds))
	}
	if len(cfg.GraphImages) > 0 {
		graphs := make([]*slide.GraphImage, 0, len(cfg.GraphImages))
		for _, item := range cfg.GraphImages {
			graphs = append(graphs, &slide.GraphImage{
				OverlayImage: item.OverlayImage,
				ShadowImage:  item.ShadowImage,
				MaskImage:    item.MaskImage,
			})
		}
		resources = append(resources, slide.WithGraphImages(graphs))
	}
	return resources
}

func buildRotateOptions(cfg RotateConfig) []rotate.Option {
	opts := make([]rotate.Option, 0, 4)
	if cfg.ImageSquareSize > 0 {
		opts = append(opts, rotate.WithImageSquareSize(cfg.ImageSquareSize))
	}
	if len(cfg.RangeAnglePos) > 0 {
		ranges := make([]option.RangeVal, 0, len(cfg.RangeAnglePos))
		for _, item := range cfg.RangeAnglePos {
			ranges = append(ranges, option.RangeVal{Min: item.Min, Max: item.Max})
		}
		opts = append(opts, rotate.WithRangeAnglePos(ranges))
	}
	if len(cfg.ThumbImageSquareSizes) > 0 {
		opts = append(opts, rotate.WithRangeThumbImageSquareSize(cfg.ThumbImageSquareSizes))
	}
	if cfg.ThumbImageAlpha > 0 {
		opts = append(opts, rotate.WithThumbImageAlpha(cfg.ThumbImageAlpha))
	}
	return opts
}

func buildRotateResources(cfg RotateConfig) []rotate.Resource {
	resources := make([]rotate.Resource, 0, 1)
	if len(cfg.Images) > 0 {
		resources = append(resources, rotate.WithImages(cfg.Images))
	}
	return resources
}

func normalizeConfig(cfg Config) (Config, error) {
	if cfg.Type == "" {
		cfg.Type = TypeClick
	}
	if cfg.Expiration <= 0 {
		cfg.Expiration = defaultExpiration
	}
	if cfg.MaxEntries <= 0 {
		cfg.MaxEntries = defaultMaxEntries
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = defaultMaxAttempts
	}
	// CleanupInterval 为 0 表示禁用后台清理，< 0 使用默认值
	if cfg.CleanupInterval < 0 {
		cfg.CleanupInterval = defaultCleanupInterval
	}
	if cfg.Click.Mode == "" {
		cfg.Click.Mode = ClickModeText
	}
	if cfg.Click.VerifyPadding <= 0 {
		cfg.Click.VerifyPadding = defaultClickPadding
	}
	if cfg.Slide.Mode == "" {
		cfg.Slide.Mode = SlideModeBasic
	}
	if cfg.Slide.VerifyPadding <= 0 {
		cfg.Slide.VerifyPadding = defaultSlidePadding
	}
	if cfg.Rotate.VerifyPadding <= 0 {
		cfg.Rotate.VerifyPadding = defaultRotatePadding
	}

	switch cfg.Type {
	case TypeClick:
		if err := validateClickConfig(cfg.Click); err != nil {
			return Config{}, err
		}
	case TypeSlide:
		if err := validateSlideConfig(cfg.Slide); err != nil {
			return Config{}, err
		}
	case TypeRotate:
		if err := validateRotateConfig(cfg.Rotate); err != nil {
			return Config{}, err
		}
	default:
		return Config{}, fmt.Errorf("%w: unsupported captcha type %q", ErrInvalidConfig, cfg.Type)
	}
	return cfg, nil
}

func validateClickConfig(cfg ClickConfig) error {
	if cfg.VerifyPadding < 0 {
		return fmt.Errorf("%w: click verify padding must be >= 0", ErrInvalidConfig)
	}
	if err := validateOptionalSize("click image size", cfg.ImageSize); err != nil {
		return err
	}
	if err := validateOptionalSize("click thumb image size", cfg.ThumbImageSize); err != nil {
		return err
	}
	if err := validateOptionalPositiveRange("click range len", cfg.RangeLen); err != nil {
		return err
	}
	for i, item := range cfg.RangeAnglePos {
		if err := validateAngleRange(item); err != nil {
			return fmt.Errorf("%w: click angle range %d %v", ErrInvalidConfig, i, err)
		}
	}
	if err := validateOptionalPositiveRange("click range verify len", cfg.RangeVerifyLen); err != nil {
		return err
	}
	if err := validateOptionalPositiveRange("click range size", cfg.RangeSize); err != nil {
		return err
	}
	if err := validateOptionalPositiveRange("click range thumb size", cfg.RangeThumbSize); err != nil {
		return err
	}
	if err := validateAlpha("click image alpha", cfg.ImageAlpha); err != nil {
		return err
	}
	if err := validateAlpha("click thumb disturb alpha", cfg.ThumbDisturbAlpha); err != nil {
		return err
	}
	if err := validateColorSet("click range colors", cfg.RangeColors); err != nil {
		return err
	}
	if err := validateColorSet("click thumb colors", cfg.RangeThumbColors); err != nil {
		return err
	}
	if err := validateColorSet("click thumb background colors", cfg.RangeThumbBgColors); err != nil {
		return err
	}
	if cfg.ThumbBgDistort < DistortNone || cfg.ThumbBgDistort > DistortLevel5 {
		return fmt.Errorf("%w: click thumb background distort must be between %d and %d", ErrInvalidConfig, DistortNone, DistortLevel5)
	}
	if cfg.ThumbBgCirclesNum < 0 {
		return fmt.Errorf("%w: click thumb background circles must be >= 0", ErrInvalidConfig)
	}
	if cfg.ThumbBgSlimLineNum < 0 {
		return fmt.Errorf("%w: click thumb background slim lines must be >= 0", ErrInvalidConfig)
	}
	if cfg.RangeLen.Max > 0 && cfg.RangeVerifyLen.Max > cfg.RangeLen.Max {
		return fmt.Errorf("%w: click verify len max must be <= range len max", ErrInvalidConfig)
	}

	switch cfg.Mode {
	case ClickModeText:
		if len(cfg.Backgrounds) == 0 || len(cfg.Chars) == 0 || len(cfg.Fonts) == 0 {
			return fmt.Errorf("%w: click text mode requires backgrounds, chars and fonts", ErrInvalidConfig)
		}
		if cfg.RangeLen.Max > 0 && len(cfg.Chars) < cfg.RangeLen.Max {
			return fmt.Errorf("%w: click chars count must cover range len max", ErrInvalidConfig)
		}
	case ClickModeShape:
		if len(cfg.Backgrounds) == 0 || len(cfg.Shapes) == 0 {
			return fmt.Errorf("%w: click shape mode requires backgrounds and shapes", ErrInvalidConfig)
		}
		if cfg.RangeLen.Max > 0 && len(cfg.Shapes) < cfg.RangeLen.Max {
			return fmt.Errorf("%w: click shapes count must cover range len max", ErrInvalidConfig)
		}
	default:
		return fmt.Errorf("%w: unsupported click mode %q", ErrInvalidConfig, cfg.Mode)
	}
	return nil
}

func validateSlideConfig(cfg SlideConfig) error {
	if cfg.VerifyPadding < 0 {
		return fmt.Errorf("%w: slide verify padding must be >= 0", ErrInvalidConfig)
	}
	if err := validateOptionalSize("slide image size", cfg.ImageSize); err != nil {
		return err
	}
	if err := validateAlpha("slide image alpha", cfg.ImageAlpha); err != nil {
		return err
	}
	if err := validateOptionalPositiveRange("slide range graph size", cfg.RangeGraphSize); err != nil {
		return err
	}
	for i, item := range cfg.RangeGraphAnglePos {
		if err := validateAngleRange(item); err != nil {
			return fmt.Errorf("%w: slide graph angle range %d %v", ErrInvalidConfig, i, err)
		}
	}
	for i, item := range cfg.DeadZoneDirections {
		if item < DeadZoneLeft || item > DeadZoneBottom {
			return fmt.Errorf("%w: slide dead zone direction %d is invalid", ErrInvalidConfig, i)
		}
	}
	if cfg.GenGraphNumber < 0 {
		return fmt.Errorf("%w: slide graph number must be >= 0", ErrInvalidConfig)
	}
	if len(cfg.Backgrounds) == 0 || len(cfg.GraphImages) == 0 {
		return fmt.Errorf("%w: slide mode requires backgrounds and graph images", ErrInvalidConfig)
	}
	for i, item := range cfg.GraphImages {
		if item.OverlayImage == nil || item.ShadowImage == nil || item.MaskImage == nil {
			return fmt.Errorf("%w: slide graph image %d requires overlay, shadow and mask", ErrInvalidConfig, i)
		}
	}
	switch cfg.Mode {
	case SlideModeBasic, SlideModeDragDrop:
		return nil
	default:
		return fmt.Errorf("%w: unsupported slide mode %q", ErrInvalidConfig, cfg.Mode)
	}
}

func validateRotateConfig(cfg RotateConfig) error {
	if cfg.VerifyPadding < 0 {
		return fmt.Errorf("%w: rotate verify padding must be >= 0", ErrInvalidConfig)
	}
	if cfg.ImageSquareSize <= 0 {
		return fmt.Errorf("%w: rotate image square size must be > 0", ErrInvalidConfig)
	}
	for i, item := range cfg.ThumbImageSquareSizes {
		if item <= 0 {
			return fmt.Errorf("%w: rotate thumb image square size %d must be > 0", ErrInvalidConfig, i)
		}
	}
	if err := validateAlpha("rotate thumb image alpha", cfg.ThumbImageAlpha); err != nil {
		return err
	}
	for i, item := range cfg.RangeAnglePos {
		if err := validateAngleRange(item); err != nil {
			return fmt.Errorf("%w: rotate angle range %d %v", ErrInvalidConfig, i, err)
		}
	}
	if len(cfg.Images) == 0 {
		return fmt.Errorf("%w: rotate mode requires images", ErrInvalidConfig)
	}
	return nil
}

func validateOptionalSize(name string, size Size) error {
	if size.Width == 0 && size.Height == 0 {
		return nil
	}
	if size.Width <= 0 || size.Height <= 0 {
		return fmt.Errorf("%w: %s must have positive width and height", ErrInvalidConfig, name)
	}
	return nil
}

func validateOptionalPositiveRange(name string, value Range) error {
	if value.Min == 0 && value.Max == 0 {
		return nil
	}
	if value.Min <= 0 || value.Max <= 0 {
		return fmt.Errorf("%w: %s min and max must be > 0", ErrInvalidConfig, name)
	}
	if value.Max < value.Min {
		return fmt.Errorf("%w: %s max must be >= min", ErrInvalidConfig, name)
	}
	return nil
}

func validateAngleRange(value Range) error {
	if value.Min < 0 || value.Max < 0 {
		return errors.New("min and max must be >= 0")
	}
	if value.Max < value.Min {
		return errors.New("max must be >= min")
	}
	if value.Max > 360 {
		return errors.New("max must be <= 360")
	}
	return nil
}

func validateAlpha(name string, value float32) error {
	if value < 0 || value > 1 {
		return fmt.Errorf("%w: %s must be between 0 and 1", ErrInvalidConfig, name)
	}
	return nil
}

func validateColorSet(name string, colors []string) error {
	if len(colors) > 255 {
		return fmt.Errorf("%w: %s length must be <= 255", ErrInvalidConfig, name)
	}
	return nil
}

func cloneConfig(cfg Config) Config {
	clone := cfg
	clone.Click.Chars = append([]string(nil), cfg.Click.Chars...)
	clone.Click.RangeAnglePos = append([]Range(nil), cfg.Click.RangeAnglePos...)
	clone.Click.RangeColors = append([]string(nil), cfg.Click.RangeColors...)
	clone.Click.RangeThumbColors = append([]string(nil), cfg.Click.RangeThumbColors...)
	clone.Click.RangeThumbBgColors = append([]string(nil), cfg.Click.RangeThumbBgColors...)
	if cfg.Click.ShadowPoint != nil {
		clone.Click.ShadowPoint = &Point{X: cfg.Click.ShadowPoint.X, Y: cfg.Click.ShadowPoint.Y}
	}
	clone.Click.Fonts = append([]*truetype.Font(nil), cfg.Click.Fonts...)
	clone.Click.Backgrounds = append([]image.Image(nil), cfg.Click.Backgrounds...)
	clone.Click.ThumbBackgrounds = append([]image.Image(nil), cfg.Click.ThumbBackgrounds...)
	if len(cfg.Click.Shapes) > 0 {
		clone.Click.Shapes = make(map[string]image.Image, len(cfg.Click.Shapes))
		for k, v := range cfg.Click.Shapes {
			clone.Click.Shapes[k] = v
		}
	}
	clone.Slide.Backgrounds = append([]image.Image(nil), cfg.Slide.Backgrounds...)
	clone.Slide.GraphImages = append([]SlideGraphImage(nil), cfg.Slide.GraphImages...)
	clone.Slide.RangeGraphAnglePos = append([]Range(nil), cfg.Slide.RangeGraphAnglePos...)
	clone.Slide.DeadZoneDirections = append([]DeadZoneDirection(nil), cfg.Slide.DeadZoneDirections...)
	clone.Rotate.Images = append([]image.Image(nil), cfg.Rotate.Images...)
	clone.Rotate.RangeAnglePos = append([]Range(nil), cfg.Rotate.RangeAnglePos...)
	clone.Rotate.ThumbImageSquareSizes = append([]int(nil), cfg.Rotate.ThumbImageSquareSizes...)
	return clone
}

func newChallengeID() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

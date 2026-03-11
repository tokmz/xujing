package captcha

import (
	"errors"
	"image"
	"image/color"
	"sync"
	"testing"
)

func TestCharsetHelpers(t *testing.T) {
	if got := NumericChars(); len(got) != 10 {
		t.Fatalf("expected 10 numeric chars, got %d", len(got))
	}
	if got := AlphaNumericChars(); len(got) < 30 {
		t.Fatalf("expected alpha numeric charset to be expanded, got %d", len(got))
	}
	if got := ChineseChars(); len(got) < 300 {
		t.Fatalf("expected chinese charset to be expanded, got %d", len(got))
	}

	first := ChineseChars()
	second := ChineseChars()
	first[0] = "x"
	if second[0] == "x" {
		t.Fatal("expected charset helper to return a copy")
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	_, err := New(Config{Type: TypeClick})
	if err == nil {
		t.Fatal("expected invalid click config error")
	}
}

func TestNewRejectsInvalidClickRangeConfig(t *testing.T) {
	_, err := New(Config{
		Type: TypeClick,
		Click: ClickConfig{
			Mode:        ClickModeShape,
			RangeLen:    Range{Min: 2, Max: 1},
			Backgrounds: []image.Image{solidImage(320, 180, color.RGBA{R: 240, G: 240, B: 240, A: 255})},
			Shapes: map[string]image.Image{
				"circle": solidImage(24, 24, color.RGBA{R: 255, G: 0, B: 0, A: 255}),
				"square": solidImage(24, 24, color.RGBA{R: 0, G: 255, B: 0, A: 255}),
			},
		},
	})
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}
}

func TestNewRejectsInvalidSlideGraphConfig(t *testing.T) {
	_, err := New(Config{
		Type: TypeSlide,
		Slide: SlideConfig{
			Backgrounds: []image.Image{solidImage(320, 180, color.RGBA{R: 220, G: 220, B: 255, A: 255})},
			GraphImages: []SlideGraphImage{{
				OverlayImage: solidImage(52, 52, color.RGBA{R: 255, G: 140, B: 0, A: 255}),
				ShadowImage:  solidImage(52, 52, color.RGBA{R: 0, G: 0, B: 0, A: 120}),
			}},
		},
	})
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}
}

func TestNewRejectsInvalidRotateConfig(t *testing.T) {
	_, err := New(Config{
		Type: TypeRotate,
		Rotate: RotateConfig{
			ImageSquareSize: -1,
			Images:          []image.Image{solidImage(240, 240, color.RGBA{R: 200, G: 255, B: 220, A: 255})},
		},
	})
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}

	_, err = New(Config{
		Type: TypeRotate,
		Rotate: RotateConfig{
			RangeAnglePos: []Range{{Min: 200, Max: 100}},
			Images:        []image.Image{solidImage(240, 240, color.RGBA{R: 200, G: 255, B: 220, A: 255})},
		},
	})
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}
}

func TestClickShapeGenerateAndVerify(t *testing.T) {
	mgr, err := New(clickShapeConfig())
	if err != nil {
		t.Fatalf("new click manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate click challenge: %v", err)
	}
	if challenge.Type != TypeClick || challenge.MasterImage == "" || challenge.ThumbImage == "" {
		t.Fatal("expected click challenge images")
	}

	impl := mgr.(*manager)
	state, ok := impl.store.load(challenge.ID)
	if !ok {
		t.Fatal("expected stored click state")
	}

	points := make([]Point, 0, len(state.ClickTargets))
	for _, target := range state.ClickTargets {
		points = append(points, Point{X: target.X + target.Width/2, Y: target.Y + target.Height/2})
	}

	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID, ClickPoints: points})
	if err != nil {
		t.Fatalf("verify click challenge: %v", err)
	}
	if !valid {
		t.Fatal("expected click challenge verification success")
	}
	if _, err := mgr.Verify(VerifyRequest{ID: challenge.ID, ClickPoints: points}); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("expected challenge deletion after success, got %v", err)
	}
}

func TestVerifyRejectsInvalidClickPayload(t *testing.T) {
	mgr, err := New(clickShapeConfig())
	if err != nil {
		t.Fatalf("new click manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate click challenge: %v", err)
	}

	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID})
	if !errors.Is(err, ErrVerifyPayload) {
		t.Fatalf("expected verify payload error, got valid=%v err=%v", valid, err)
	}
	if valid {
		t.Fatal("expected invalid click payload to fail verification")
	}
	if _, ok := mgr.(*manager).store.load(challenge.ID); !ok {
		t.Fatal("expected invalid payload not to delete challenge")
	}
}

func TestSlideGenerateAndVerify(t *testing.T) {
	mgr, err := New(slideConfig())
	if err != nil {
		t.Fatalf("new slide manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate slide challenge: %v", err)
	}
	if challenge.Type != TypeSlide || challenge.MasterImage == "" || challenge.TileImage == "" {
		t.Fatal("expected slide challenge images")
	}

	impl := mgr.(*manager)
	state, ok := impl.store.load(challenge.ID)
	if !ok || state.SlideTarget == nil {
		t.Fatal("expected stored slide state")
	}

	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID, SlidePoint: state.SlideTarget})
	if err != nil {
		t.Fatalf("verify slide challenge: %v", err)
	}
	if !valid {
		t.Fatal("expected slide challenge verification success")
	}
}

func TestVerifyRejectsInvalidSlidePayload(t *testing.T) {
	mgr, err := New(slideConfig())
	if err != nil {
		t.Fatalf("new slide manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate slide challenge: %v", err)
	}

	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID})
	if !errors.Is(err, ErrVerifyPayload) {
		t.Fatalf("expected verify payload error, got valid=%v err=%v", valid, err)
	}
	if valid {
		t.Fatal("expected invalid slide payload to fail verification")
	}
}

func TestRotateGenerateAndVerify(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new rotate manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate rotate challenge: %v", err)
	}
	if challenge.Type != TypeRotate || challenge.MasterImage == "" || challenge.ThumbImage == "" {
		t.Fatal("expected rotate challenge images")
	}

	impl := mgr.(*manager)
	state, ok := impl.store.load(challenge.ID)
	if !ok {
		t.Fatal("expected stored rotate state")
	}
	angle := 360 - state.RotateTarget
	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID, RotateAngle: &angle})
	if err != nil {
		t.Fatalf("verify rotate challenge: %v", err)
	}
	if !valid {
		t.Fatal("expected rotate challenge verification success")
	}
}

func TestVerifyRejectsInvalidRotatePayload(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new rotate manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate rotate challenge: %v", err)
	}

	valid, err := mgr.Verify(VerifyRequest{ID: challenge.ID})
	if !errors.Is(err, ErrVerifyPayload) {
		t.Fatalf("expected verify payload error, got valid=%v err=%v", valid, err)
	}
	if valid {
		t.Fatal("expected invalid rotate payload to fail verification")
	}
}

func TestSetConfigAndRefreshUseLatestType(t *testing.T) {
	mgr, err := New(clickShapeConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	first, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate first challenge: %v", err)
	}

	cfg := rotateConfig()
	if err := mgr.SetConfig(cfg); err != nil {
		t.Fatalf("set config: %v", err)
	}

	refreshed, err := mgr.Refresh(first.ID)
	if err != nil {
		t.Fatalf("refresh challenge: %v", err)
	}
	if refreshed.Type != TypeRotate {
		t.Fatalf("expected refreshed type rotate, got %s", refreshed.Type)
	}
}

func TestSetConfigUpdatesMaxEntries(t *testing.T) {
	cfg := rotateConfig()
	cfg.MaxEntries = 2
	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	first, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate first challenge: %v", err)
	}
	second, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate second challenge: %v", err)
	}

	impl := mgr.(*manager)
	if _, ok := impl.store.load(first.ID); !ok {
		t.Fatal("expected first challenge to exist before shrinking max entries")
	}
	if _, ok := impl.store.load(second.ID); !ok {
		t.Fatal("expected second challenge to exist before shrinking max entries")
	}

	cfg.MaxEntries = 1
	if err := mgr.SetConfig(cfg); err != nil {
		t.Fatalf("set config: %v", err)
	}

	impl.store.mu.Lock()
	defer impl.store.mu.Unlock()
	if impl.store.maxEntries != 1 {
		t.Fatalf("expected max entries to update to 1, got %d", impl.store.maxEntries)
	}
	if len(impl.store.items) != 1 {
		t.Fatalf("expected store to shrink to 1 entry, got %d", len(impl.store.items))
	}
}

func TestConcurrentGenerateAndVerify(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	const workers = 16
	const rounds = 8

	var wg sync.WaitGroup
	errCh := make(chan error, workers*rounds)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				challenge, genErr := mgr.Generate()
				if genErr != nil {
					errCh <- genErr
					return
				}

				state, ok := mgr.(*manager).store.load(challenge.ID)
				if !ok {
					errCh <- errors.New("challenge state missing")
					return
				}

				angle := 360 - state.RotateTarget
				valid, verifyErr := mgr.Verify(VerifyRequest{ID: challenge.ID, RotateAngle: &angle})
				if verifyErr != nil {
					errCh <- verifyErr
					return
				}
				if !valid {
					errCh <- errors.New("expected concurrent verify to succeed")
					return
				}
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("concurrent flow failed: %v", err)
		}
	}
}

func clickShapeConfig() Config {
	return Config{
		Type: TypeClick,
		Click: ClickConfig{
			Mode:               ClickModeShape,
			RangeLen:           Range{Min: 1, Max: 1},
			RangeAnglePos:      []Range{{Min: 10, Max: 20}},
			RangeColors:        []string{"#FF0000", "#00FF00", "#0000FF"},
			DisplayShadow:      true,
			ShadowColor:        "#333333",
			ShadowPoint:        &Point{X: 2, Y: 2},
			ImageAlpha:         0.9,
			RangeThumbBgColors: []string{"#F5F5F5", "#E8E8E8"},
			ThumbBgDistort:     DistortLevel2,
			ThumbBgCirclesNum:  6,
			ThumbBgSlimLineNum: 4,
			ThumbDisturbAlpha:  0.6,
			VerifyPadding:      10,
			Backgrounds:        []image.Image{solidImage(320, 180, color.RGBA{R: 240, G: 240, B: 240, A: 255})},
			Shapes: map[string]image.Image{
				"circle": solidImage(24, 24, color.RGBA{R: 255, G: 0, B: 0, A: 255}),
				"square": solidImage(24, 24, color.RGBA{R: 0, G: 255, B: 0, A: 255}),
				"star":   solidImage(24, 24, color.RGBA{R: 0, G: 0, B: 255, A: 255}),
			},
		},
	}
}

func slideConfig() Config {
	return Config{
		Type: TypeSlide,
		Slide: SlideConfig{
			ImageAlpha:         0.85,
			RangeGraphAnglePos: []Range{{Min: 5, Max: 15}},
			DeadZoneDirections: []DeadZoneDirection{DeadZoneLeft, DeadZoneRight},
			Backgrounds:        []image.Image{solidImage(320, 180, color.RGBA{R: 220, G: 220, B: 255, A: 255})},
			GraphImages: []SlideGraphImage{{
				OverlayImage: solidImage(52, 52, color.RGBA{R: 255, G: 140, B: 0, A: 255}),
				ShadowImage:  solidImage(52, 52, color.RGBA{R: 0, G: 0, B: 0, A: 120}),
				MaskImage:    solidImage(52, 52, color.RGBA{R: 255, G: 255, B: 255, A: 255}),
			}},
		},
	}
}

func rotateConfig() Config {
	return Config{
		Type: TypeRotate,
		Rotate: RotateConfig{
			ImageSquareSize: 240,
			ThumbImageAlpha: 0.85,
			Images:          []image.Image{solidImage(240, 240, color.RGBA{R: 200, G: 255, B: 220, A: 255})},
		},
	}
}

func solidImage(width, height int, fill color.RGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fill)
		}
	}
	return img
}

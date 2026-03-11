package captcha

import "testing"

func BenchmarkManagerGenerateRotate(b *testing.B) {
	mgr, err := New(rotateConfig())
	if err != nil {
		b.Fatalf("new manager: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, genErr := mgr.Generate(); genErr != nil {
			b.Fatalf("generate challenge: %v", genErr)
		}
	}
}

func BenchmarkManagerRefreshRotate(b *testing.B) {
	mgr, err := New(rotateConfig())
	if err != nil {
		b.Fatalf("new manager: %v", err)
	}

	challenge, err := mgr.Generate()
	if err != nil {
		b.Fatalf("generate seed challenge: %v", err)
	}
	currentID := challenge.ID

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refreshed, refreshErr := mgr.Refresh(currentID)
		if refreshErr != nil {
			b.Fatalf("refresh challenge: %v", refreshErr)
		}
		currentID = refreshed.ID
	}
}

func BenchmarkManagerGenerateVerifyRotate(b *testing.B) {
	mgr, err := New(rotateConfig())
	if err != nil {
		b.Fatalf("new manager: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		challenge, genErr := mgr.Generate()
		if genErr != nil {
			b.Fatalf("generate challenge: %v", genErr)
		}
		state, ok := mgr.(*manager).store.load(challenge.ID)
		if !ok {
			b.Fatal("challenge state missing")
		}
		angle := 360 - state.RotateTarget
		valid, verifyErr := mgr.Verify(VerifyRequest{ID: challenge.ID, RotateAngle: &angle})
		if verifyErr != nil {
			b.Fatalf("verify challenge: %v", verifyErr)
		}
		if !valid {
			b.Fatal("expected verification to succeed")
		}
	}
}

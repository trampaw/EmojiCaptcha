package emojicaptcha

import (
	"testing"
)

func TestGetCaptcha(t *testing.T) {
	captcha, err := GetCaptcha("", 6)
	if err != nil {
		t.Fatalf("GetCaptcha failed: %v", err)
	}

	if captcha == nil {
		t.Fatal("GetCaptcha returned nil captcha")
	}

	if captcha.Image == nil {
		t.Error("Captcha image is nil")
	}

	if captcha.Solution == "" {
		t.Error("Captcha solution is empty")
	}

	if len(captcha.Options) != 6 {
		t.Errorf("Expected 6 options, got %d", len(captcha.Options))
	}

	solutionFound := false
	for _, option := range captcha.Options {
		if option == captcha.Solution {
			solutionFound = true
			break
		}
	}

	if !solutionFound {
		t.Error("Solution not found in options")
	}
}

func TestGetCaptchaCustomVariants(t *testing.T) {
	variantCounts := []int{4, 8, 10}

	for _, count := range variantCounts {
		captcha, err := GetCaptcha("", count)
		if err != nil {
			t.Fatalf("GetCaptcha with %d variants failed: %v", count, err)
		}

		if len(captcha.Options) != count {
			t.Errorf("Expected %d options, got %d", count, len(captcha.Options))
		}
	}
}

func TestNew(t *testing.T) {
	ec := New("")
	if ec == nil {
		t.Fatal("New returned nil")
	}

	if ec.background == "" {
		t.Error("Background path is empty")
	}
}

func TestEmojiCaptchaGenerate(t *testing.T) {
	ec := New("")
	captcha, err := ec.Generate(6)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if captcha == nil {
		t.Fatal("Generate returned nil captcha")
	}

	if captcha.Image == nil {
		t.Error("Captcha image is nil")
	}

	if captcha.Solution == "" {
		t.Error("Captcha solution is empty")
	}

	if len(captcha.Options) != 6 {
		t.Errorf("Expected 6 options, got %d", len(captcha.Options))
	}
}

func TestSupportedEmojis(t *testing.T) {
	if len(SupportedEmojis) == 0 {
		t.Error("SupportedEmojis is empty")
	}

	if len(SupportedEmojis) != len(EmojisFiles) {
		t.Errorf("SupportedEmojis length (%d) doesn't match EmojisFiles length (%d)",
			len(SupportedEmojis), len(EmojisFiles))
	}

	for _, emoji := range SupportedEmojis {
		if _, exists := EmojisFiles[emoji]; !exists {
			t.Errorf("Emoji %s in SupportedEmojis but not in EmojisFiles", emoji)
		}
	}
}

func TestEmojisFiles(t *testing.T) {
	if len(EmojisFiles) == 0 {
		t.Error("EmojisFiles is empty")
	}

	for emoji, path := range EmojisFiles {
		if emoji == "" {
			t.Error("Found empty emoji key in EmojisFiles")
		}
		if path == "" {
			t.Errorf("Empty path for emoji %s", emoji)
		}
	}
}

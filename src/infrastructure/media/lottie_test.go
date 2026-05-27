package media

import (
	"testing"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
)

func TestIsZipBuffer(t *testing.T) {
	if !IsZipBuffer([]byte{0x50, 0x4b, 0x03, 0x04, 0x00}) {
		t.Fatal("expected ZIP magic to match")
	}
	if IsZipBuffer([]byte{0x00, 0x00, 0x00, 0x00}) {
		t.Fatal("expected non-ZIP buffer to not match")
	}
}

func TestShouldConvertLottieSticker(t *testing.T) {
	original := config.MediaLottieConvertEnabled
	config.MediaLottieConvertEnabled = true
	defer func() { config.MediaLottieConvertEnabled = original }()

	zipHeader := []byte{0x50, 0x4b, 0x03, 0x04, 0x00}
	if !ShouldConvertLottieSticker(LottieStickerMimeType, zipHeader) {
		t.Fatal("application/was should convert")
	}
	if ShouldConvertLottieSticker("image/webp", zipHeader) {
		t.Fatal("image/webp should not convert")
	}
	if !ShouldConvertLottieSticker("application/octet-stream", zipHeader) {
		t.Fatal("zip with application/* mime should convert")
	}

	config.MediaLottieConvertEnabled = false
	if ShouldConvertLottieSticker(LottieStickerMimeType, zipHeader) {
		t.Fatal("conversion disabled should skip")
	}
}

func TestDetermineExtensionLottie(t *testing.T) {
	if ext := determineExtension("", LottieStickerMimeType); ext != ".webp" {
		t.Fatalf("determineExtension() = %q, want .webp", ext)
	}
}

package media

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/sirupsen/logrus"
)

const LottieStickerMimeType = "application/was"

// IsZipBuffer reports whether data looks like a ZIP archive (PK\x03\x04).
func IsZipBuffer(data []byte) bool {
	return len(data) >= 4 &&
		data[0] == 0x50 &&
		data[1] == 0x4b &&
		data[2] == 0x03 &&
		data[3] == 0x04
}

// IsLottieStickerMime reports WhatsApp Lottie sticker mimetype.
func IsLottieStickerMime(mimeType string) bool {
	return strings.EqualFold(strings.TrimSpace(mimeType), LottieStickerMimeType)
}

// ShouldConvertLottieSticker decides whether downloaded bytes should be converted to WebP.
func ShouldConvertLottieSticker(mimeType string, data []byte) bool {
	if !config.MediaLottieConvertEnabled {
		return false
	}
	if IsLottieStickerMime(mimeType) {
		return true
	}
	// Some engines report generic mime types; still convert when payload is a Lottie ZIP.
	return IsZipBuffer(data) && strings.HasPrefix(strings.ToLower(mimeType), "application/")
}

// ConvertLottieZipToWebp renders a Lottie sticker ZIP to animated WebP via the Node converter.
func ConvertLottieZipToWebp(ctx context.Context, zipData []byte) ([]byte, error) {
	if len(zipData) == 0 {
		return nil, fmt.Errorf("empty lottie input")
	}
	if !IsZipBuffer(zipData) {
		return nil, fmt.Errorf("lottie input is not a valid ZIP")
	}

	script, err := resolveLottieConverterScript()
	if err != nil {
		return nil, err
	}

	nodeBin := strings.TrimSpace(os.Getenv("NODE_BIN"))
	if nodeBin == "" {
		nodeBin = "node"
	}

	cmd := exec.CommandContext(ctx, nodeBin, script)
	cmd.Env = append(os.Environ(), fmt.Sprintf("LOTTIE_DEFAULT_DELAY_MS=%d", config.MediaLottieDefaultDelayMs))
	cmd.Stdin = bytes.NewReader(zipData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("lottie converter failed: %s", msg)
	}

	out := stdout.Bytes()
	if len(out) == 0 {
		return nil, fmt.Errorf("lottie converter produced empty output")
	}
	return out, nil
}

// MaybeConvertLottieSticker converts Lottie ZIP stickers to animated WebP when enabled.
// Returns possibly updated bytes, mime type, and whether conversion happened.
func MaybeConvertLottieSticker(ctx context.Context, mimeType string, data []byte) (converted []byte, newMime string, ok bool, err error) {
	newMime = mimeType
	if !ShouldConvertLottieSticker(mimeType, data) {
		return data, newMime, false, nil
	}

	webp, err := ConvertLottieZipToWebp(ctx, data)
	if err != nil {
		return data, newMime, false, err
	}

	logrus.Infof("Converted Lottie sticker from %s (%d bytes) to animated WebP (%d bytes)", mimeType, len(data), len(webp))
	return webp, "image/webp", true, nil
}

func resolveLottieConverterScript() (string, error) {
	if custom := strings.TrimSpace(config.MediaLottieConverterScript); custom != "" {
		if _, err := os.Stat(custom); err != nil {
			return "", fmt.Errorf("lottie converter script not found at %s: %w", custom, err)
		}
		return custom, nil
	}

	candidates := []string{
		"/app/tools/lottie-converter/convert.mjs",
		filepath.Join("tools", "lottie-converter", "convert.mjs"),
	}

	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "tools", "lottie-converter", "convert.mjs"))
	}

	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "tools", "lottie-converter", "convert.mjs"))
	}

	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		candidate = filepath.Clean(candidate)
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("lottie converter script not found (install Node deps in tools/lottie-converter or set MEDIA_LOTTIE_CONVERTER_SCRIPT)")
}

package media

import "github.com/aldinokemal/go-whatsapp-web-multidevice/config"

// ShouldAutoDownload resolves whether incoming media should be downloaded automatically.
func ShouldAutoDownload(deviceMediaAutoDownload bool) bool {
	if config.MediaSettingsPerDeviceEnabled {
		return deviceMediaAutoDownload
	}
	return config.MediaAutoDownload
}

# EMBEDDED WEB UI

Generated: 2026-05-27

## OVERVIEW

UI is embedded in the Go binary (`go:embed`) and served by Fiber. Vue 3 plain JS modules, Fomantic UI, Axios (`window.http`), custom delimiters `[[`, `]]`.

## STRUCTURE

```text
views/
├── index.html              # Platform + App sections, component registration
├── assets/app.css
└── components/
    ├── AuthPanel.js        # API key, profile, accounts, account keys
    ├── DeviceManager.js    # Devices, account filter, X-Device-Id context
    ├── DeviceSettings.js   # Per-device settings accordion (incl. retention, media)
    ├── SessionKeyManager.js # Session API keys per device
    ├── App*.js, Send*.js, … # Operational cards (require selected device)
    └── generic/FormRecipient.js
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Auth / API key UX | `AuthPanel.js` | Stores key in `localStorage` → `window.applyApiKeyHeader`. |
| Device context | `DeviceManager.js`, `index.html` | Emits `device-selected`; sets `X-Device-Id` on `window.http`. |
| Device settings UI | `DeviceSettings.js` | PATCH `/admin/devices/{id}/settings` or device-scoped routes. |
| Session keys | `SessionKeyManager.js` | `/me/keys` filtered by device. |
| Add component | `components/*.js`, `index.html` | import → register in `Vue.createApp({ components })`. |

## CONVENTIONS

- Default export = Vue options object from `.js` (no `.vue` SFCs).
- API via `window.http` (base path + `X-API-Key` + device header).
- Websocket: `?device_id=` query param.
- Platform section works without selected device; App/Send sections gated on device.
- Feedback: `showSuccessInfo` / `showErrorInfo`.

## ANTI-PATTERNS

- Do not call raw `axios` for API routes (misses auth/device/base path).
- Do not add components without registering in `index.html`.
- Do not use old field names (`auto_download_media` → `media_auto_download`).
- Rebuild/restart server after view changes (`go:embed`).

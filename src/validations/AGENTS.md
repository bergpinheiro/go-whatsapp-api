# VALIDATIONS

Generated: 2026-05-27

## OVERVIEW

Validation functions enforce request shape before usecases touch whatsmeow, storage, or media helpers.

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Send validation | `send_validation.go` | Phone, file-vs-URL, MIME, max sizes, polls. |
| Chat validation | `chat_validation.go` | Default limit/offset before rules. |
| Group validation | `group_validation.go` | whatsmeow participant actions. |
| Message validation | `message_validation.go` | Download/update/react; watch bool `Required`. |
| Device settings | (in usecase) | Numeric bounds e.g. `history_retention_days >= 0` in `device_settings.go`. |
| Tests | `*_test.go` | Table-driven. |

## CONVENTIONS

- `validation.ValidateStructWithContext(ctx, &request, validation.Field(...))`.
- Wrap ozzo errors: `pkgError.ValidationError(err.Error())`.
- Phones: international format; Indonesian `08...` fails; `@everyone` bypasses phone check.
- Max sizes align with `config.WhatsappSettingMax*`.

## ANTI-PATTERNS

- No `validation.Required` on plain `bool` when `false` is valid.
- No accepting both file and URL when exactly one is required.
- Do not validate auth/API keys here; auth usecase owns that.

# Task 06 — Mailer abstraction

**Priority:** 06 · **Owner:** Dev B · **Block:** 1 · **Status:** not started
**Blocked by:** ⚠️ **teacher B2** (Resend path only) — SMTP + log paths are NOT blocked

## Goal
A `Mailer` interface with a dev (Mailpit) implementation, a log fallback, and — if approved — a Resend REST implementation.

## Depends on
- Task 03

## Scope
- [ ] `internal/mail`: `type Mailer interface { Send(ctx, to, subject, body string) error }`
- [ ] `smtpMailer` — stdlib `net/smtp` to `cfg.SMTPAddr` (`mailpit:1025`), from `cfg.MailFrom`; plain-text body is fine
- [ ] `logMailer` — writes the message to the server log (used for `MAIL_PROVIDER=log` and as a wrapper that always also logs the code)
- [ ] `resendMailer` — **only if B2 = yes** — `POST https://api.resend.com/emails`, `Authorization: Bearer $RESEND_API_KEY`, JSON `{from, to, subject, text}`, via `net/http`; no SDK
- [ ] `New(cfg) Mailer` factory switching on `MAIL_PROVIDER`
- [ ] `noopMailer` for tests

## Done when
- With `MAIL_PROVIDER=smtp`, a test `Send` shows up in Mailpit's UI
- Factory returns the right impl per env; unknown value → error at startup
- (if B2=yes) a manual `Send` via `resendMailer` against a real key lands an email

## Notes / gotchas
- `net/smtp` is frozen but fine for this. No STARTTLS needed against Mailpit.
- Whatever the provider, the auth flows (Task 07) also `log.Printf` the code so a demo never depends on mail delivery.
- If B2 = "mock only": delete `resendMailer` from scope, keep `smtp` + `log`.

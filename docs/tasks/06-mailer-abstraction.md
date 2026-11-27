# Task 06 — Mailer abstraction

**Priority:** 06 · **Owner:** Dev B · **Block:** 1 · **Status:** done
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
A `Mailer` interface with a Mailpit (SMTP) implementation used in dev and prod, and a log fallback.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [x] `internal/mail`: `type Mailer interface { Send(ctx, to, subject, body string) error }` — in `internal/mail/mailer.go`. `service` declares its own identical `Mailer` interface (declared by the consumer), so it does not import `mail` ✅ 2026-11-22
- [x] `smtpMailer` — stdlib `net/smtp` to `cfg.SMTPAddr` (`mailpit:1025`), from `cfg.MailFrom`; plain-text body is fine — `internal/mail/smtp.go`; rejects `\r`/`\n` in `to`, `subject` and `from` (header injection) ✅ 2026-11-22
- [x] `logMailer` — writes the message to the server log (used for `MAIL_PROVIDER=log` and as a wrapper that always also logs the code) — the server also always logs the code, in `AuthService.Register` ✅ 2026-11-22
- [x] `New(cfg) Mailer` factory switching on `MAIL_PROVIDER` — implemented as `mail.New(provider, smtpAddr, from)` (takes the three strings instead of the whole config, so `mail` does not import `config`); `config` gained `MailProvider` (default `smtp`) and `MailFrom` (default `no-reply@shop.local`) ✅ 2026-11-22
- [x] `noopMailer` for tests — exported through `mail.NewNoop()` ✅ 2026-11-22

## Done when
- With `MAIL_PROVIDER=smtp`, a test `Send` shows up in Mailpit's UI ✅ verified 2026-11-22: registering a user sends "Your Shell Shop confirmation code" to this project's Mailpit (UI on host port **8026**)
- Factory returns the right impl per env; unknown value → error at startup ✅ (`TestNew`; a server started with `MAIL_PROVIDER=bogus` exits with an explicit error)

## Notes / gotchas
- `net/smtp` is frozen but fine for this. No STARTTLS needed against Mailpit.
- ~~The auth flows also `log.Printf` the code so a demo never depends on mail delivery.~~ **Removed 2026-11-27**: codes are stored hashed, so printing them in clear in the server log defeated that; a test now checks they are never logged. Only `MAIL_PROVIDER=log` (development) prints the message. If Mailpit were down during a demo, start the server with `MAIL_PROVIDER=log`.
- Prod also uses Mailpit (teacher answer B2): its web UI is served on a subdomain behind a reverse proxy and must be protected with `MP_UI_AUTH`, since it shows every confirmation/reset code.
- Mailpit is published on host ports **1026** (SMTP) and **8026** (UI), not 1025/8025, because those are often taken by other projects. Inside the Docker network it is still `mailpit:1025` / `mailpit:8025`.
- `AuthService.Register` sends the mail but does not fail if sending fails (the account already exists; the user can request a new code in Task 07). ~~The code is also logged.~~ (no longer, see above)

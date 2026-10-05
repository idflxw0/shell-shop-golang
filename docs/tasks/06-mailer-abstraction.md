# Task 06 — Mailer abstraction

**Priority:** 06 · **Owner:** Dev B · **Block:** 1 · **Status:** not started
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
A `Mailer` interface with a Mailpit (SMTP) implementation used in dev and prod, and a log fallback.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [ ] `internal/mail`: `type Mailer interface { Send(ctx, to, subject, body string) error }`
- [ ] `smtpMailer` — stdlib `net/smtp` to `cfg.SMTPAddr` (`mailpit:1025`), from `cfg.MailFrom`; plain-text body is fine
- [ ] `logMailer` — writes the message to the server log (used for `MAIL_PROVIDER=log` and as a wrapper that always also logs the code)
- [ ] `New(cfg) Mailer` factory switching on `MAIL_PROVIDER`
- [ ] `noopMailer` for tests

## Done when
- With `MAIL_PROVIDER=smtp`, a test `Send` shows up in Mailpit's UI
- Factory returns the right impl per env; unknown value → error at startup

## Notes / gotchas
- `net/smtp` is frozen but fine for this. No STARTTLS needed against Mailpit.
- Whatever the provider, the auth flows ([Task 07](07-confirmation-and-reset-flows.md)) also `log.Printf` the code so a demo never depends on mail delivery.
- Prod also uses Mailpit (teacher answer B2): its web UI is served on a subdomain behind a reverse proxy and must be protected with `MP_UI_AUTH`, since it shows every confirmation/reset code.

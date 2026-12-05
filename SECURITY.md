# Security policy

## Supported versions

Security fixes go into the latest release. Upgrade with
`go install github.com/tahmidbintaslim/go-anything@latest` before reporting, in case it is already fixed.

| Version | Supported |
| --- | --- |
| Latest release (0.x) | Yes |
| Older releases | No |

## Reporting a vulnerability

Please report it privately, not in a public issue: use
[Report a vulnerability](https://github.com/tahmidbintaslim/go-anything/security/advisories/new) on the repository's Security tab.

Include what you found, how to reproduce it, which version and platform you used, and what an
attacker could do with it. You'll get a reply within a few days, and you'll hear when a fix is out.
If you'd like credit in the release notes, say how you want to be named.

## What counts

go-anything talks to your apps on purpose. `record` proxies traffic to the legacy app you name,
and `verify` sends recorded requests to the `--target` you name, so pointing them at a server you
don't trust is like sending it that traffic yourself. That alone is not a vulnerability.

These are in scope:

- A secret that `record` should redact (the headers and body fields listed in the README) written
  to a fixture as-is.
- Fixtures or generated files written outside the directory you gave, or with wider permissions
  than 0600 (files) and 0700 (the fixture folder).
- `record` listening on anything but the address you gave (127.0.0.1:9000 by default).
- `verify` sending a request anywhere but `--target`.
- A crafted fixture or `config.json` that makes go-anything run commands or read files.
- The code `init` generates being unsafe to deploy as written (for example, missing server timeouts).
- The release pipeline: published binaries not matching the tagged source and `checksums.txt`.

## Disclosure

Once a fix is released, the advisory is published with credit to the reporter, unless they prefer
otherwise.

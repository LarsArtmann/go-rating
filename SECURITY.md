# Security Policy

## Supported Versions

| Version        | Supported |
| -------------- | --------- |
| Latest release | ✅        |
| Older releases | ❌        |
| `master`       | ✅        |

No release is tagged yet, so the `master` branch is the only version today.
From the first tag on, only the latest release receives security fixes. Please
update to the latest version before reporting issues found in older releases.

## Reporting a Vulnerability

Please do **not** open public issues for security problems. Report privately instead:

- **GitHub Security Advisory**: https://github.com/LarsArtmann/go-rating/security/advisories/new

### What to include

- Vulnerability type and severity
- Steps to reproduce
- Potential impact
- Proof of concept (if available)

### Response commitments

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## Security Practices

- The CI workflow, `.github/workflows/ci.yml`, runs `govulncheck` on every push and pull request and scans the git history with gitleaks
- Dependabot, `.github/dependabot.yml`, keeps the pinned GitHub Actions up to date

This module has no third-party dependencies, which removes the dependency supply chain from its attack surface.

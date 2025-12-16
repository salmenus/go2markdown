# GitHub Configuration

Effective CI/CD for the go2markdown repository.

## Philosophy

**Start simple. Add complexity when code demands it.**

We follow the principle: *"Do things that don't scale, then scale things that work."*

## Current Setup

### `workflows/ci.yml` - Quality Gates ✅ **ACTIVE**

**What it does:**
- ✅ Secret detection (Gitleaks) - prevents credential leaks
- ✅ **Go quality gates** - linting, tests, build verification (golangci-lint, gofmt, goimports)
- ✅ Code quality (Biome) - TypeScript/JavaScript linting
- ✅ Structure validation - ensures required files exist

**Runs on:**
- Every push to any branch
- Pull requests to `main`, `feat/*`, `fix/*`

**Duration:** ~2-5 minutes (scales with codebase)

### Local Development (`lefthook.yml`)

Pre-commit hooks run locally:
- Secret detection
- Code formatting (gofmt, goimports, biome)
- Commit message validation (Conventional Commits)

Pre-push hooks run locally:
- Comprehensive linting (golangci-lint)
- Tests for changed packages

**Install hooks:**
```bash
# If lefthook is installed
lefthook install
```

## Go Quality Gates (ACTIVE)

### What's Included

**Formatting & Imports:**
- `gofmt` - Code formatting validation
- `goimports` - Import organization and formatting

**Linting:**
- `golangci-lint` - Comprehensive linting with 20+ analyzers
- Configuration: `.golangci.yml`
- Focus: Bugs, correctness, security, performance

**Testing:**
- Unit tests with race detection (`-race`)
- 3-minute timeout
- Runs on all packages automatically

**Build Verification:**
- Static binaries (`CGO_ENABLED=0`)
- Ensures `main.go` builds successfully (if present)

### Configuration

See `.golangci.yml` for linter configuration. Key settings:
- Go 1.25
- Security checks enabled
- Performance checks (prealloc)
- Error handling validation (errcheck, errorlint)

## Next Growth Phases

### Phase 3: Comprehensive Testing (When needed)
- Integration tests
- Coverage reporting (60% threshold)
- Benchmark tracking

### Phase 4: Advanced Security (Future)
- Dependency scanning (Dependabot) ✅ Already active
- CodeQL analysis
- Trivy vulnerability scanning
- Weekly security audits

### Phase 5: PR Automation (Future)
- Size analysis
- Auto-labeling
- Performance regression detection

## Why This Approach?

**DevOps Wisdom:**
> "Perfect CI for zero code is wasted effort. Ship code, then ship CI that protects it."

**Benefits:**
- ✅ CI/Local parity - same checks run locally (lefthook) and in CI
- ✅ Fast feedback - catches issues before PR review
- ✅ Focused checks - only runs what's needed
- ✅ CI grows naturally with codebase

## Quick Reference

### For Developers

**Quick Commands:**
```bash
# Format code
gofmt -w .

# Organize imports
goimports -w .

# Run linter
golangci-lint run

# Run tests
go test -v -race ./...

# Build
go build .
```

**Before committing:**
```bash
# Hooks run automatically, but you can test manually:
lefthook run pre-commit
```

**Before pushing:**
```bash
# Hooks run automatically, but you can test manually:
lefthook run pre-push
```

**Commit message format:**
```
<type>(<scope>): <description>

Examples:
- feat(parser): add DOCX table support
- fix(converter): resolve image extraction issue
- test(parser): add unit tests for PDF parsing
- docs: update README
```

### For Maintainers

**Modifying Linter Rules:**
1. Edit `.golangci.yml`
2. Test locally: `golangci-lint run`
3. Document any significant rule changes

**When CI needs change:**
1. Edit `.github/workflows/ci.yml`
2. Test on a feature branch
3. Document changes here

**Adding New Tools:**
1. Add to lefthook if pre-commit/pre-push
2. Add to CI workflow if needed
3. Update this README

## Security

**Non-negotiable:** Secret detection runs on every push.

If Gitleaks finds a secret:
1. ❌ CI blocks the merge
2. Remove the secret from code
3. Invalidate the leaked credential
4. Use environment variables instead

## Support

**Issues with CI?**
- Check workflow logs: Actions tab
- Review this README
- Open an issue with `ci/cd` label

---

**Remember:** This CI grows with your code. Don't add checks for code that doesn't exist yet.


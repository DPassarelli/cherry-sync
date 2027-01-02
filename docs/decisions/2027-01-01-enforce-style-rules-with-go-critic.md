# Enforce mechanical style rules with go-critic and ruleguard

Status: Accepted

## Decision

Check STYLE.md's mechanical rules with go-critic, run on its own at a pinned version through `go run`, with the project's own ruleguard rules for what go-critic does not cover. Run it as a style check separate from `go vet` and the test suite. Do not adopt golangci-lint for it.

## Why

STYLE.md's rules were enforced only by review, and CodeRabbit missed most violations in a canary PR (#152). go-critic covers the result-count cap directly, and ruleguard expresses the rest as short patterns: no init statement in an `if` outside the comma-ok forms, no returned cleanup func, and the result cap for function literals. Each rule is pinned by a fixture-based test that runs the real check.

Keeping style apart from vet and the tests means a style finding never reads as a bug or a behavior failure.

The accepted costs:

- ruleguard loads its rules only if its `dsl` package is a requirement of the module, so `go.mod` carries a dependency that no build uses. The rules file's build tag keeps it out of the binary, and `go mod tidy` drops the requirement if the rules file goes away.
- go-critic cannot exempt a single finding, not even with a `//nolint` comment, so a rule that has exceptions must leave them to ruleguard or drop them. STYLE.md's "small positional tuple" exception to the result cap was dropped for this reason.
- The doc-comment rules (every declaration, name first, a purpose comment per file) cannot be expressed as ruleguard patterns and stay with review for now.

## Alternatives rejected

- **golangci-lint.** It runs the same go-critic and ruleguard setup with the same findings, but its docs discourage installing it with `go install`, `go run` or `go tool`. Pinning it would take a second mechanism beside the one gosec already uses.
- **revive.** It caps results and file length, but has no rule against init statements in an `if`, and its doc-comment rule checks only exported names.
- **A fully home-made checker.** It could cover the doc-comment rules too, but it's the most code to write and test, for rules that existing tools mostly cover already.

## Revisit if

- The doc-comment rules get automated, and the tool that does it could also take over the rules here.
- go-critic gains per-finding suppression, or stops being maintained.
- golangci-lint supports a `go run`-style pinned install, or the project adopts it for other linters.

# Website documentation rules

## Command formatting

- Show all shell commands in fenced `sh` code blocks, never as inline code.

## Installation commands

- Never add explicit version numbers, release tags, commit hashes, or branch names to installation commands in website documentation or examples.
- Install the library with `go get github.com/waterkyuu/go-intl`, without an `@version` suffix.
- Install the standalone CLI with `go install github.com/waterkyuu/go-intl/cmd/go-intl@latest`. Never replace `@latest` with a specific version.
- Run AOT generation through `go run github.com/waterkyuu/go-intl/cmd/go-intl` without a version suffix so it uses the application's selected module version.

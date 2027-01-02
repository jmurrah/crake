# Crake

Crake is a Go CLI that creates Next.js applications with optional Supabase database and Vercel hosting setup. The guided flow can provision both projects and verify the Vercel Production deployment.

## Quick start

Download the archive for your operating system and architecture and extract the Crake executable. Each release includes the pinned Supabase and Vercel CLIs inside that executable. Crake prepares them offline as you use the selected providers. [Crake releases](https://github.com/jmurrah/crake/releases)

### Guided init

Open a terminal and start guided setup.

~~~sh
crake init
~~~

[Guided init reference](docs/init-onboarding.md)

Choose a name, framework and application settings. Database and hosting default to **None**. Selecting Supabase or Vercel creates and connects a new project. Review the proposed changes before confirming. [Guided setup](docs/init-onboarding.md)

See [Supabase](docs/providers/supabase.md) and [Vercel](docs/providers/vercel.md) for authentication, generated files, defaults and supported cloud operations.

## Managed tools and offline docs

Release downloads bundle both provider CLIs. Crake verifies the pinned archive checksum and executable version before installing it into its private versioned per-user cache. Subsequent lookups trust the regular executable already installed in that cache. The bundled versions work independently of provider tools on your PATH.

~~~sh
crake docs
~~~

[Local provider references](internal/toolchain/reference/README.md)

The docs command prints the directory of the embedded reference bundle. Open its `README.md` to find the full Supabase and Vercel documentation text, published OpenAPI schemas, pinned CLI help, and Crake's hosted workflow notes. This works offline and without provider credentials. Set `CRAKE_CACHE_DIR` to use a different directory.

### Install this checkout with bundled provider CLIs

Run these commands from the **Crake project directory**, the folder containing `go.mod`. The release builder downloads the pinned Supabase and Vercel archives, verifies their checksums, and embeds them in the Crake executable. It writes that executable to Go's bin directory. Future guided init runs prepare the provider tools from the executable without another download.

~~~sh
GOTOOLCHAIN=auto go run ./internal/toolchain/releasebuild -output "$(go env GOPATH)/bin/crake"
export PATH="$(go env GOPATH)/bin:$PATH"
rehash
type -a crake
crake --help
~~~

[Crake release builder](docs/release-and-recovery.md#releasing-crake-with-managed-tools) · [Go run documentation](https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program)

If you set `GOBIN`, choose that directory for the builder's output and `PATH`. Add the `export PATH` line to `~/.zshrc` to keep it for future terminals. A later `go install ./cmd/crake` overwrites this bundled executable with a plain source build. After pulling new code, rerun the release builder command above. Source builds can prepare provider tools separately with `crake tools setup supabase vercel`. [Go install documentation](https://pkg.go.dev/cmd/go#hdr-Compile_and_install_packages_and_dependencies) · [Crake managed tools](#managed-tools-and-offline-docs)

## Connection status

Status shows each connection in the current project, or in a generated app selected with `--project`. Supply a connection name to check only that connection. The offline option inspects local configuration without contacting providers. [Connection manifest and status reference](docs/project-model.md#connections)

~~~sh
crake connections
crake connections database
crake connections hosting --project my-app
crake connections --project my-app --offline
~~~

[Connection status reference](docs/project-model.md#connections)

## Prerequisites and recovery

Build with Go 1.26 or later. Scaffolding requires Node.js, npm, npx and your selected package manager. Use an interactive terminal. Set `CRAKE_PLAIN_PROMPTS=1` for numbered prompts. Apps created from the Crake checkout go under `.test-apps/`. Elsewhere, they go under the current directory.

See the provider pages for optional environment variables and sign-in options. The [connection manifest](docs/project-model.md#connections) contains identities, not secrets.

~~~sh
crake init my-app
crake init my-app --debug
~~~

[Guided init and recovery](docs/init-onboarding.md) · [Node.js installation](https://nodejs.org/en/download) · [Vercel CLI authentication](https://vercel.com/docs/cli/global-options) · [Supabase token permissions](https://supabase.com/docs/guides/platform/personal-access-tokens)

Enter the same project name from the original directory to continue interrupted cloud setup. Crake cleanup never deletes local application code. [Recovery](docs/init-onboarding.md#retry-and-cleanup)

## Project documentation

- Provider support and remaining work — [Supabase](docs/providers/supabase.md) · [Vercel](docs/providers/vercel.md)
- [Testing the current CLI](docs/development-and-verification.md#test-the-current-cli) covers local tests and hosted verification.
- [Roadmap](ROADMAP.md) covers current delivery status, the next proposed changes, and the evidence each needs.
- [Code map](internal/README.md) shows the current components, key entry points and package guides.
- [Architecture](ARCHITECTURE.md) explains the operating model and links to design notes by topic.
- [Dependency register](docs/dependencies.md) records tool choices, when they apply, and how to verify them.
- [Terminal style guide](docs/terminal-style.md) defines the CLI's visual and interaction conventions.
- [Contributor guidance](AGENTS.md) covers implementation and review.

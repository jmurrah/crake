# Crake

Crake is a Go CLI that creates Next.js applications with optional Supabase database and Vercel hosting setup. The guided flow can provision both projects and verify the first Vercel Production deployment.

## Quick start

Download the archive for your operating system and architecture and extract the Crake executable. Each release includes the pinned Supabase and Vercel CLIs inside that executable. Crake prepares them offline as you use the selected providers. [Crake releases](https://github.com/jmurrah/crake/releases)

### Guided init

Open a terminal and start guided setup.

~~~sh
crake init
~~~

[Guided init reference](docs/init-onboarding.md)

Choose a project name, Next.js, a database and hosting. Both service menus default to **None**. Use the arrow keys and Enter. After the selections, Crake connects to the chosen providers and shows the available organizations, regions and teams. For each project, choose **Create and configure now**, **Create only**, or **Skip this provider**. Review the targets before Crake creates the app or cloud resources.

Supabase and Vercel offer browser sign-in inside guided init through their bundled CLIs. To use a scoped Supabase personal access token, choose the masked prompt or set `SUPABASE_ACCESS_TOKEN`. When Crake configures Vercel, the first Production deployment is selected by default. Review it before publishing, or choose **Skip for now**. Crake generates the Supabase database password unless you supply one. Credentials and runtime settings stay out of `platform.yaml`. Projects created for manual setup are recorded under `resources` in `platform.yaml`. Configured projects appear under `connections`. If setup stops after creating resources, choose Retry, keep the resources for a later resume, or review and confirm cleanup. [Setup and recovery reference](docs/init-onboarding.md) · [Supabase CLI sign-in and token permissions](https://supabase.com/docs/guides/platform/personal-access-tokens) · [Vercel CLI sign-in](https://vercel.com/docs/cli/login)

## Managed tools and offline docs

Release downloads bundle both provider CLIs. Crake verifies and extracts a bundled CLI into its versioned per-user cache the first time it is needed. The bundled versions work independently of provider tools on your PATH.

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

## Connections

Status shows each connection in the current project, or in a generated app selected with `--project`. Supply a connection name to check only that connection. The offline option inspects local configuration without contacting providers. [Connection manifest and status reference](docs/project-model.md#connections)

~~~sh
crake connections
crake connections database
crake connections hosting --project my-app
crake connections --project my-app --offline
~~~

## Non-interactive Supabase setup

Crake requires Go 1.26 or later to build and a supported Node.js LTS release with npm to scaffold. The existing unattended Supabase workflow uses a project name argument and provider settings on non-interactive input. Use `crake init --check` to verify those settings. [Hosted smoke test](docs/development-and-verification.md#hosted-smoke-test)

Set these environment variables in the shell that runs Crake. Supply both secrets through your shell or secret manager.

| Variable | Value |
| --- | --- |
| `SUPABASE_ACCESS_TOKEN` | Supabase personal access token with access to the selected organization |
| `SUPABASE_DB_PASSWORD` | Strong database password for the new project |
| `SUPABASE_ORG_SLUG` | Organization slug |
| `SUPABASE_REGION` | Specific region code, such as `us-east-1` |

To check the generated app's production build from the Crake checkout, run `(cd .test-apps/my-app && npm run build)`.

Crake records the project ref in `.crake-supabase-ref` before checking database and REST readiness. App configuration goes into `.env.local` and contains the project URL and publishable key. The starter migration grants anonymous SELECT access to the fixture through a row-level security policy. Crake verifies the fixture with the publishable key before reporting success.

If readiness or connection fails after the ref is recorded, run `crake init my-app --resume` from the original directory with `SUPABASE_ACCESS_TOKEN` set. If creation returned a ref but saving it failed, fix local storage, set `SUPABASE_ORG_SLUG`, and run `crake init my-app --resume <supabase-ref>`. Crake checks the ref, app name, and organization against Supabase before saving it. If the create request failed before returning a ref, confirm the result in the Supabase dashboard before retrying.

The `init` command resolves the current release of `create-next-app`, displays its version while installing, and reports the installed Next.js version on success. Run `crake init my-app --debug` to see npm and installer output. The initializer creates the app, installs dependencies, and writes the lockfile. From the Crake checkout root, apps go into `.test-apps/`. Elsewhere, they go into your current directory. Choose a fresh name with lowercase letters, digits, and single hyphens between words.

## Deploy a preview

Crake uses a project's hosting connection to select the deployment adapter. A single supported connection is selected automatically. When several connections support previews, choose one by name. Use the same connection when resuming. [Connection configuration](docs/project-model.md#connections)

~~~sh
crake preview my-app --connection hosting
crake preview my-app --connection hosting --resume
~~~

### Vercel setup

Select a disposable Vercel team project with a ready Production baseline. Vercel assigns a project's first deployment to Production, so Crake requires the baseline before uploading the app. Crake uses its [bundled Vercel CLI](#managed-tools-and-offline-docs) for release downloads. Crake uses `deploy --project` and authentication via `VERCEL_TOKEN`. For a declared connection, put the team ID in `account`, the project ID in `project_id`, and set the token in `VERCEL_TOKEN` or the declared `auth_env`. Existing apps without a manifest can use `VERCEL_TOKEN`, `VERCEL_ORG_ID`, and `VERCEL_PROJECT_ID` in the environment. [Vercel deploy options](https://vercel.com/docs/cli/deploy) · [Vercel CLI authentication](https://vercel.com/docs/cli/global-options)

The Preview command supplies the generated app's Supabase URL and publishable key to the Preview build and runtime, waits for the exact deployment, and checks `/api/smoke`. If Deployment Protection applies, set the project's existing `VERCEL_AUTOMATION_BYPASS_SECRET` for the smoke request. [Vercel automation access](https://vercel.com/docs/deployment-protection/methods-to-bypass-deployment-protection/protection-bypass-automation)

Run `crake preview my-app --resume` from the Crake checkout after an interruption. The saved attempt under the app's `.vercel/` directory scopes recovery to the same team, project, Supabase ref, and deployment. If there is no matching deployment yet, resume waits for it. An unresolved submission stays recorded for reconciliation in the Vercel dashboard.

## Project documentation

- [Testing the current CLI](docs/development-and-verification.md#test-the-current-cli) covers offline checks, hosted smoke tests, and expected results.
- [Roadmap](ROADMAP.md) covers current delivery status, the next proposed changes, and the evidence each needs.
- [Architecture](ARCHITECTURE.md) explains the operating model and links to design notes by topic.
- [Dependency register](docs/dependencies.md) records tool choices, when they apply, and how to verify them.
- [Terminal style guide](docs/terminal-style.md) defines the CLI's visual and interaction conventions.
- [Contributor guidance](AGENTS.md) covers implementation and review.

# Crake

Crake is a Go CLI for creating new applications. Its first workflow generates a Next.js App Router starter with TypeScript and npm using the official Next.js initializer.

## Build and run

Use Go 1.23 or later to build Crake. Use a supported Node.js LTS release with npm to create and run the app. Initialization needs access to the npm registry.

~~~sh
go build ./cmd/crake
./crake init my-app
cd .test-apps/my-app
npm run dev
~~~

Open [http://localhost:3000](http://localhost:3000). Run `npm run build` for a production build.

The `init` command runs the current stable `create-next-app` release, which creates the app, installs dependencies, and writes the lockfile. From the Crake checkout root, apps go into `.test-apps/`. Elsewhere, they go into your current directory. Choose a fresh name with lowercase letters, digits, and single hyphens between words.

[ROADMAP.md](ROADMAP.md) covers hosted Supabase provisioning and Vercel deployment.

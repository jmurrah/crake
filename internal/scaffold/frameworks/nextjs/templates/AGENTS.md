# Project guidance

This app uses the Next.js App Router. Routes and layouts live in `app/` or `src/app/`.

- Use the package manager indicated by the lockfile. Run the development, lint, and build commands defined in `package.json` as appropriate.
- Check the installed Next.js documentation in `node_modules/next/dist/docs/` when available. Use documentation for the installed version when checking framework behavior.
- When present, `platform.yaml` records cloud connections. Keep credentials in environment variables or the provider's secret store. Put only values intended to reach the browser in `NEXT_PUBLIC_*` variables.
- Confirm the provider project and environment before changing cloud resources or deploying.

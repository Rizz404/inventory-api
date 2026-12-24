# Releases

Merging to `main` builds the image and releases it to staging and production.

A change that touches only `*.md` files in the root, `documentation/`, `.github/copilot-instructions.md`, `config/README.md`, or `.github/dependabot.yaml` runs only the secret scan and is not released. `docs/` (Swagger) and `assets/` (PDF fonts) are part of the application and always run everything.

**Re-run all jobs** on the newest `main` run releases it anyway. To turn skipping off, set `force-full: true` in `.github/workflows/ci.yaml`.

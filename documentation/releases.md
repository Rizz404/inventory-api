# Releases

Merging to `main` builds the image and releases it to staging and production.

A change that touches only `*.md` files in the root, `documentation/`, `.github/copilot-instructions.md`, `config/README.md`, or `.github/dependabot.yaml` runs only the secret scan and is not released. `docs/` (Swagger) and `assets/` (PDF fonts) are part of the application and always run everything.

## Fast release

When you are sure of a change, an admin can merge without waiting for the pull request checks:

```sh
gh pr merge <number> --merge --admin
```

The same checks then run once on `main`, and staging and production still wait for all of them. If one fails, production keeps the previous version, but `main` stays broken until it is fixed. Cancel the pull request run if it is still going. Do not use this for database migrations, authentication, or payment changes without a recovery plan.

The image is built beside the tests, so Docker Hub can hold an image whose tests failed. It is never deployed.

## Forcing a release

**Re-run all jobs** on the newest `main` run releases it anyway. To turn skipping off, set `force-full: true` in `.github/workflows/ci.yaml`.

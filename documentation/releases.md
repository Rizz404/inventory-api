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

## Flash release

The shortest path, for a change you are completely sure of. Label the pull request, then merge it without waiting:

```sh
gh pr edit <number> --add-label flash
gh pr merge <number> --merge --admin
```

It skips the smoke test and staging and goes straight to production. The image scan runs beside the deployment: if it fails, the release is already live, so fix it or run **Rollback production**. The Go tests, the secret scan, the database backup, and the health check on the server still run. If the new version is unhealthy, the server restores the previous image, but production can be down for a few minutes.

The normal path is used instead when the change touches a migration, schema, or SQL file, when an earlier change has not reached production, or when the run is a re-run. Staging keeps its old version until the next normal release.

## Forcing a release

**Re-run all jobs** on the newest `main` run releases it anyway. To turn skipping off, set `force-full: true` in `.github/workflows/ci.yaml`.

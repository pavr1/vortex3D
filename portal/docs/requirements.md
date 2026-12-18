# Vortex 3D portal

Date: 2026-12-18. Location: `portal/` (repo root, NOT inside `apps/`: it is not an app, so it does not appear in the Apps tab). Everything runs in containers; this one serves the main panel.

## Decisions
- The portal is `apps/index.html` (the "Vortex 3D nube" panel, the main link) served by nginx from its own container: `docker compose up --build` in `portal/`, then http://localhost:8000.
- The image is built with the repo root as context and contains only the panel (`apps/`), the static apps (e.g. `merger/`) and the root folders the panel reads (`Logo/`, `docs/`, `sources/`, served at `/Logo`, `/docs`, `/sources` so `../Logo/x` from `/index.html` resolves). Apps with a backend (`seller`, `ideas`, `syncer`) run in their own containers and are excluded from the image (`Dockerfile.dockerignore`).
- Links from the panel to apps with a backend use `link` in each `app.json` (`http://localhost:808x`); the panel prefers `link` over `entry`.
- `apps/dev.ps1` starts every app that has a `docker-compose.yml`, plus this portal (`.\dev.ps1 up`).
- Hosting: not chosen yet. Local container tests first; the same images will be deployed to a host later (then `link` values change to the public URLs).

## Open tasks
- [ ] The Documents and Ideas tabs of the panel use artifact-only APIs (`db_list`, `read_asset`); they do not work from this container. Decide whether to move them to the Ideas/Syncer backends.
- [ ] Panel paths outside `apps/` (`../Litofanías`, `../STLs`, `../respaldos`) are not in the image; decide what the portal should show for them.
- [ ] Put HTTPS and a login in front of everything before exposing it outside this machine.

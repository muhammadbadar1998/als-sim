# Simplifications

## Landed

- None yet.

## Remaining

- One SoA state type shared by the runner, module, snapshot, kymograph, and dashboard serializer.
- One seeded RNG owned by the runner; the module receives it as an argument and never allocates
  randomness.
- One `SimModule` interface for the ALS module and future modules; no dashboard-specific engine
  hooks.
- One embedded dashboard bundle; no npm, bundler, CDN, or separate asset pipeline.
- One work-doc parser that returns raw Markdown, escaped HTML, and checkbox counts for all six
  trackers.
- One sweep runner used by the dashboard job manager; no duplicate simulation loop in the HTTP
  handler.

# Issues

## Open

- **Calibration values are unverified.** The parameter table in `.kilo/BIO_CONTEXT.md` contains
  starting values only. They must be tuned against the reference mechanisms and recorded as
  measured findings before any biological claim.
- **Browser console check may be un-runnable.** The sandbox may have no browser. The dashboard
  smoke covers HTTP, SSE, and CSV; the browser click-through and console check will be recorded as
  un-runnable if no browser is available.
- **Git history depends on initialization.** ALS started without `.git`. The bootstrap commit
  requires `git init` plus `git add` and `git commit`; if git is unavailable, the files remain
  untracked and the step is marked blocked.
- **Sweep performance is bounded.** The default sweep uses a reduced population and duration to
  keep the dashboard responsive. Record the exact settings with every sweep result.

## Resolved

- None yet.

## Notes

- The append-only plugin blocks `write` over existing `.kilo/work/*.md`. Use `edit` and keep the
  existing text in `oldString`.
- The engine and biology packages must not import `net/http` or dashboard packages.
- External scientific repositories are calibration references only; do not vendor or execute them.

## Cross-references

- Engine and biology invariants: `AGENTS.md`, `.kilo/BIO_CONTEXT.md`.
- Process and dashboard rules: `.kilo/WORKFLOW.md`.

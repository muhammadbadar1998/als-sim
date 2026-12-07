# DESIGN.md: ALS Axon Lab

## Identity

A local scientific instrument, not a marketing page. The dashboard is used on a laptop during a
demo and by one researcher at a time. The visual language is a dark lab readout: quiet surfaces,
one green survival accent, and data as the main event.

## Audience

- Researchers who need to read ATP, track integrity, jam density, and a phase boundary quickly.
- Demo viewers who need the four-scenario story to be obvious without a slide deck.

## Dial

ENERGY 1 / RHYTHM 2 / MOTION 1

- ENERGY 1: calm, dense, no decorative flourishes.
- RHYTHM 2: a predictable panel grid with a few stronger breaks (the presenter strip, the phase map).
- MOTION 1: hover, focus, progress, and live data only. No scroll reveal, parallax, or decorative animation.

## Palette

- Background `#0d1013`, panel `#14181d`, raised panel `#1a2026`, border `#2b333b`.
- Text `#e7ebef`, muted text `#a7b3bf`.
- Accent `#46c99a` (survival, primary action, focus).
- Amber `#d9a441` (anchored cargo).
- Red `#df6b55` (starving, collapse, danger).

Reason: the dark surface keeps the axon and kymograph canvases dominant in a dim room. Green is the
single accent and is reserved for survival and the primary action. Amber and red are semantic
states, never decoration.

## Typography

- System sans for interface text: `system-ui, -apple-system, "Segoe UI", Roboto, Helvetica, Arial, sans-serif`.
- Monospace for numbers: `ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", monospace`.

Reason: sans text is legible at projector distance, and tabular monospace keeps changing values from
jittering.

## Composition

- The live axon, kymograph, and distal ATP chart are the focal point of the Live tab.
- The stat row is a compact instrument readout, not a set of marketing cards.
- The presenter strip is the one strong break: four numbered steps, one narration line, one progress bar.
- The comparison table is the evidence. It has an empty state, a threshold note, and a data-derived takeaway.
- The phase map is the finale. Color is anchored to the 1.50 ATP threshold, cells show values, and an accessible table holds the same data.

## Motion

Hover, active, focus, progress, and live canvas updates only. `prefers-reduced-motion: reduce` stops
transitions and animation. Nothing loops, floats, or bounces.

## Accessibility

- WCAG AA contrast for text and state labels.
- 44 px minimum targets for buttons, tabs, and selects.
- Visible focus ring on every interactive element.
- Every control has an accessible name. Canvas views carry a live text description.
- Empty, loading, and error states exist for the comparison table, phase map, parameters, and work docs.

## Anti-Slop Notes

- No gradients, glow, glass, or decorative background grids.
- No fabricated data. Every number comes from engine telemetry or a sweep result.
- No dead controls. A control that cannot act is disabled with a reason or removed.
- No em dashes and no AI marketing vocabulary.
- The footer states the model caveat: model observations, not validated biology.

import { $, fix, getJSON, hooks, postJSON, setStatus, state } from './state.js';
import { renderPairedBody } from './validation.js';

export const DEMO_STEPS = [
  {
    key: 'baseline',
    label: 'Healthy',
    narration: 'Step 1: healthy tracks and a moderate SNPH brake. Watch distal ATP stay above the survival threshold.',
  },
  {
    key: 'stmn2-loss-snph-brake',
    label: 'ALS-like',
    narration: 'Step 2: STMN2 is depleted and SNPH anchoring is high. Tracks fray, mitochondria stay parked, and distal ATP falls. This is the brake-dominated state.',
  },
  {
    key: 'stmn2-loss-snph-release',
    label: 'Release the brake',
    narration: 'Step 3: STMN2 is still depleted, but SNPH anchoring is low and release is fast. Cargo moves and distal ATP recovers. This is the dominant rescue.',
  },
  {
    key: 'dual-rescue',
    label: 'Dual rescue',
    narration: 'Step 4: STMN2 is restored and the brake is released. Does dual rescue add over release alone? Evidence: the direct paired Dual rescue minus Release the brake effect after Run key comparison.',
  },
];
const DEMO_SECONDS = 120;
const DEMO_PACE = 16;
const DEMO_SEEDS = 10;

function demoStepForPreset(preset) {
  return DEMO_STEPS.findIndex((s) => s.key === preset);
}

export function setDemoStep(index) {
  state.demo.index = index;
  document.querySelectorAll('.demo-step').forEach((el) => {
    const i = Number(el.dataset.step);
    el.classList.toggle('is-active', i === index);
    el.classList.toggle('is-done', !!state.demo.done[i]);
  });
  const narration = $('demo-narration');
  if (narration) {
    if (index >= 0 && index < DEMO_STEPS.length) {
      narration.textContent = DEMO_STEPS[index].narration;
    } else {
      narration.textContent = 'All four steps complete. Run the 10-seed comparison to fill the paired evidence, or open the phase map.';
    }
  }
  const evidence = $('demo-evidence');
  if (evidence) {
    const rel = state.pairedEffects.find((p) => /^Release the brake - ALS-like$/i.test(p.label));
    const dual = state.pairedEffects.find((p) => /^Dual rescue - ALS-like$/i.test(p.label));
    const dualRelease = state.pairedEffects.find((p) => /^Dual rescue - Release the brake$/i.test(p.label));
    if (rel && dual && dualRelease) {
      evidence.textContent = 'Server evidence: release minus ALS-like ' + fix(rel.mean_diff, 2) + ' ATP (95% CI ' + fix(rel.ci95_low, 2) + ' to ' + fix(rel.ci95_high, 2) + '); dual minus ALS-like ' + fix(dual.mean_diff, 2) + ' ATP (95% CI ' + fix(dual.ci95_low, 2) + ' to ' + fix(dual.ci95_high, 2) + '); dual minus release ' + fix(dualRelease.mean_diff, 2) + ' ATP (95% CI ' + fix(dualRelease.ci95_low, 2) + ' to ' + fix(dualRelease.ci95_high, 2) + ').';
    } else {
      evidence.textContent = 'Run key comparison to fill the evidence line.';
    }
  }
  updateDemoButtons();
}

export function updateDemoButtons() {
  const busy = state.demo.running;
  const idx = state.demo.index;
  const start = $('btn-demo-start');
  const next = $('btn-demo-next');
  const reset = $('btn-demo-reset');
  if (start) start.disabled = busy;
  if (next) next.disabled = busy || idx >= DEMO_STEPS.length;
  if (reset) reset.disabled = busy;
}

export function setDemoBusy(busy) {
  state.demo.running = busy;
  const ids = [
    'btn-play', 'btn-step', 'btn-reset', 'btn-seed', 'seed', 'speed',
    'btn-apply', 'btn-defaults', 'btn-export', 'btn-preset', 'preset-select',
    'btn-sweep', 'btn-compare', 'btn-phase', 'btn-compare-clear', 'btn-compare-csv',
    'btn-validation-run', 'btn-scorecard-run', 'btn-eda-start', 'eda-seeds', 'eda-duration', 'eda-seed', 'eda-scenario',
    'btn-sens-start', 'sens-seeds', 'sens-duration', 'sens-seed',
    'btn-sens-global-start', 'sens-global-samples', 'sens-global-duration', 'sens-global-seed',
    'btn-sens-sobol-start', 'sens-sobol-samples', 'sens-sobol-duration', 'sens-sobol-seed', 'sens-sobol-repeats', 'sens-sobol-group',
    'btn-pcr-start', 'pcr-seeds', 'pcr-duration', 'pcr-seed', 'pcr-scenario',
    'btn-horizon-start', 'horizon-seeds', 'horizon-duration', 'horizon-seed',
    'btn-conf-start', 'conf-seeds', 'conf-duration', 'conf-seed',
    'btn-gly-start', 'gly-seeds', 'gly-duration', 'gly-seed',
    'btn-scope-start', 'scope-stage', 'scope-seeds', 'scope-duration', 'scope-seed',
  ];
  for (const id of ids) {
    const el = $(id);
    if (el) el.disabled = busy;
  }
  document.querySelectorAll('[data-demo]').forEach((b) => { b.disabled = busy; });
  const fileLabel = document.querySelector('label.btn.file');
  if (fileLabel) fileLabel.classList.toggle('is-disabled', busy);
  const cancel = $('btn-demo-cancel');
  if (cancel) cancel.hidden = !busy;
  for (const id of ['btn-eda-cancel', 'btn-sens-cancel', 'btn-sens-global-cancel', 'btn-sens-sobol-cancel', 'btn-pcr-cancel', 'btn-horizon-cancel', 'btn-conf-cancel', 'btn-gly-cancel', 'btn-scope-cancel']) {
    const el = $(id);
    if (el) el.hidden = !busy;
  }
  updateDemoButtons();
}

function updateDemoProgress(p) {
  if (!p) return;
  const bar = $('demo-progress');
  const label = $('demo-progress-label');
  const dur = Number(p.duration_s) || DEMO_SECONDS;
  const sim = Number(p.sim_seconds) || 0;
  const total = Math.max(1, Number(p.total) || 1);
  const step = Math.max(0, Number(p.step) || 0);
  const frac = Math.min(1, Math.max(0, (step + Math.min(1, sim / dur)) / total));
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : frac;
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, step + 1) + ' of ' + total + ' - sim ' + fix(sim, 0) + ' / ' + fix(dur, 0) + ' s';
  }
}

export function updateDemoProgressFromStatus(st) {
  if (!st) return;
  const bar = $('demo-progress');
  const label = $('demo-progress-label');
  const total = Math.max(1, Number(st.total) || 1);
  const done = Math.max(0, Number(st.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = st.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (st.status === 'done') label.textContent = 'complete';
    else if (st.status === 'cancelled') label.textContent = 'cancelled';
    else if (st.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

function meanResults(results) {
  const n = results.length || 1;
  const mean = (key) => results.reduce((sum, r) => sum + (Number(r[key]) || 0), 0) / n;
  return {
    distal_atp: mean('distal_atp'),
    nmj_health: mean('nmj_health'),
    dying_back: mean('dying_back'),
    mean_track_integrity: mean('mean_track_integrity'),
    jam_density: mean('jam_density'),
    stationary_fraction: mean('stationary_fraction'),
    motor_atp: mean('motor_atp'),
    attached_fraction: mean('attached_fraction'),
    mean_stress: mean('mean_stress'),
    mean_size: mean('mean_size'),
    mito_count: Math.round(mean('mito_count')),
  };
}

function verdictFor(t) {
  return (Number(t.distal_atp) || 0) >= state.threshold && (Number(t.nmj_health) || 0) >= 0.5 ? 'Survives' : 'Collapse';
}

export function renderCompareTable() {
  const body = $('compare-body');
  if (!body) return;
  body.textContent = '';
  if (state.compareRows.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 15;
    td.className = 'hint';
    td.textContent = 'No runs yet. Start with Healthy.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  for (const row of state.compareRows) {
    const tr = document.createElement('tr');
    const label = document.createElement('td');
    label.textContent = row.label;
    tr.appendChild(label);
    const n = document.createElement('td');
    n.className = 'num';
    n.textContent = String(row.n || 1);
    tr.appendChild(n);
    const atp = document.createElement('td');
    atp.className = 'num';
    atp.textContent = fix(row.distal_atp, 2);
    tr.appendChild(atp);
    const ci = document.createElement('td');
    ci.className = 'num';
    ci.textContent = row.n > 1 && Number.isFinite(Number(row.ci_low)) && Number.isFinite(Number(row.ci_high))
      ? '[' + fix(row.ci_low, 2) + ', ' + fix(row.ci_high, 2) + ']'
      : '-';
    tr.appendChild(ci);
    const surv = document.createElement('td');
    surv.className = 'num';
    surv.textContent = Number.isFinite(Number(row.survival_fraction))
      ? (Number(row.survival_count) || 0) + '/' + (row.n || 1) + ' (' + fix(Number(row.survival_fraction) * 100, 0) + '%)'
      : '-';
    tr.appendChild(surv);
    for (const key of ['motor_atp', 'attached_fraction']) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = key === 'attached_fraction' ? fix((Number(row[key]) || 0) * 100, 0) + '%' : fix(row[key], 2);
      tr.appendChild(td);
    }
    const stress = document.createElement('td');
    stress.className = 'num';
    stress.textContent = fix(row.mean_stress, 4);
    tr.appendChild(stress);
    const size = document.createElement('td');
    size.className = 'num';
    size.textContent = fix(row.mean_size, 2);
    tr.appendChild(size);
    for (const key of ['nmj_health', 'dying_back', 'mean_track_integrity', 'jam_density', 'stationary_fraction']) {
      const td = document.createElement('td');
      td.className = 'num';
      const v = Number(row[key]);
      td.textContent = Number.isFinite(v) ? fix(v, 2) : 'n/a';
      tr.appendChild(td);
    }
    const verdict = document.createElement('td');
    verdict.textContent = row.verdict;
    verdict.className = row.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
    tr.appendChild(verdict);
    body.appendChild(tr);
  }
}

export function renderPairedEffects() {
  const wrap = $('paired-wrap');
  if (wrap) wrap.hidden = state.pairedEffects.length === 0;
  renderPairedBody('paired-body', state.pairedEffects);
}

function buildTakeaway(rows) {
  if (!rows.length) return '';
  const sorted = rows.slice().sort((a, b) => (Number(b.distal_atp) || 0) - (Number(a.distal_atp) || 0));
  const top = sorted[0];
  const low = sorted[sorted.length - 1];
  const survives = rows.filter((r) => r.verdict === 'Survives').length;
  const ns = rows.map((r) => Number(r.n) || 1);
  const sameN = ns.every((n) => n === ns[0]);
  const nLabel = sameN ? (ns[0] > 1 ? ns[0] + '-seed mean' : 'single seed') : 'mixed seeds';
  if (rows.length === 1) {
    return 'Observed (' + nLabel + '): ' + top.label + ' ends at ' + fix(top.distal_atp, 2) +
      ' ATP (NMJ ' + fix(top.nmj_health, 2) + ', track ' + fix(top.mean_track_integrity, 2) + ', ' + top.verdict + ').';
  }
  let text = 'Observed (' + nLabel + '): ' + survives + ' of ' + rows.length + ' scenarios survive. ' +
    top.label + ' is highest at ' + fix(top.distal_atp, 2) + ' ATP; ' +
    low.label + ' is lowest at ' + fix(low.distal_atp, 2) + ' ATP.';
  const crosses = rows.filter((r) => r.n > 1 && Number.isFinite(Number(r.ci_low)) && Number.isFinite(Number(r.ci_high)) && Number(r.ci_low) <= state.threshold && Number(r.ci_high) >= state.threshold);
  if (crosses.length > 0) {
    text += ' The 95% CI for ' + crosses.map((r) => r.label).join(' and ') + ' crosses the ' + fix(state.threshold, 2) + ' ATP threshold.';
  }
  const survRows = rows.filter((r) => Number.isFinite(Number(r.survival_fraction)));
  if (survRows.length === rows.length) {
    text += ' Survival: ' + rows.map((r) => r.label + ' ' + (Number(r.survival_count) || 0) + '/' + (r.n || 1)).join(', ') + '.';
  }
  const als = rows.find((r) => /ALS-like/i.test(r.label));
  const release = rows.find((r) => /release/i.test(r.label));
  const releasePair = state.pairedEffects.find((p) => /^Release the brake - ALS-like$/i.test(p.label));
  if (als && release) {
    if (releasePair && Number.isFinite(Number(releasePair.ci95_low))) {
      const pairText = '+' + fix(releasePair.mean_diff, 2) + ' ATP (95% CI ' + fix(releasePair.ci95_low, 2) + ' to ' + fix(releasePair.ci95_high, 2) + ')';
      if (Number(releasePair.ci95_low) > 0) {
        text += ' The paired release effect is ' + pairText + '.';
      } else {
        text += ' The paired release effect is ' + pairText + ', and the 95% CI crosses zero.';
      }
    } else if (als.verdict === 'Collapse' && release.verdict === 'Survives') {
      text += ' Releasing the SNPH brake restores distal ATP above the threshold in this run.';
    } else if (als.verdict === 'Collapse' && release.verdict === 'Collapse') {
      text += ' Releasing the SNPH brake alone does not restore distal ATP in this run.';
    }
  }
  const dualRelease = state.pairedEffects.find((p) => /^Dual rescue - Release the brake$/i.test(p.label));
  if (dualRelease && Number.isFinite(Number(dualRelease.mean_diff)) && Number.isFinite(Number(dualRelease.ci95_low))) {
    const sign = Number(dualRelease.mean_diff) >= 0 ? '+' : '';
    const dualText = sign + fix(dualRelease.mean_diff, 2) + ' ATP (95% CI ' + fix(dualRelease.ci95_low, 2) + ' to ' + fix(dualRelease.ci95_high, 2) + ')';
    const n = Number(dualRelease.n) || 0;
    if (Number(dualRelease.ci95_low) > 0) {
      text += ' Dual rescue minus Release the brake is ' + dualText + '. In this ' + n + '-seed demo the dual point estimate is above release, but the 310-seed v4 block still records the combination as unresolved because the difference is inside its minimum detectable difference.';
    } else {
      text += ' Dual rescue minus Release the brake is ' + dualText + ', which crosses zero. The demo does not resolve the combination question; v4 also records it as unresolved.';
    }
  }
  return text;
}

export function updateTakeaway() {
  const el = $('takeaway');
  if (!el) return;
  if (state.compareRows.length === 0) {
    el.hidden = true;
    el.textContent = '';
    return;
  }
  el.hidden = false;
  el.textContent = buildTakeaway(state.compareRows);
}

function upsertCompareRow(row) {
  const idx = state.compareRows.findIndex((r) => r.label === row.label);
  if (idx >= 0) state.compareRows[idx] = row;
  else state.compareRows.push(row);
  renderCompareTable();
  updateTakeaway();
}

export function clearCompare() {
  state.compareRows = [];
  state.pairedEffects = [];
  state.demo.done = [false, false, false, false];
  renderCompareTable();
  renderPairedEffects();
  updateTakeaway();
  setDemoStep(0);
  hooks.renderRepro();
}

export function applyDemoResults(st) {
  if (!st || !Array.isArray(st.results) || st.results.length === 0) return;
  const first = st.results[0];
  if (first && Number.isFinite(Number(first.threshold))) {
    state.threshold = Number(first.threshold);
    hooks.updateThresholdLabels();
  }
  const grouped = st.label === 'comparison' || st.label === 'validation';
  if (grouped && Array.isArray(st.summaries) && st.summaries.length > 0) {
    state.compareRows = st.summaries.map((s) => ({
      label: s.label,
      n: s.stats.n,
      distal_atp: s.stats.distal_atp_mean,
      ci_low: s.stats.distal_atp_ci95_low,
      ci_high: s.stats.distal_atp_ci95_high,
      survival_count: s.stats.survival_count,
      survival_fraction: s.stats.survival_fraction,
      survival_ci_low: s.stats.survival_ci95_low,
      survival_ci_high: s.stats.survival_ci95_high,
      motor_atp: s.stats.motor_atp_mean,
      attached_fraction: s.stats.attached_fraction_mean,
      mean_stress: s.stats.mean_stress_mean,
      mean_size: s.stats.mean_size_mean,
      fused: Math.round(s.stats.fused_mean || 0),
      fissioned: Math.round(s.stats.fissioned_mean || 0),
      nmj_health: s.stats.nmj_health_mean,
      dying_back: s.stats.dying_back_mean,
      mean_track_integrity: s.stats.track_integrity_mean,
      break_fraction: s.stats.break_fraction_mean,
      activity_state: s.stats.activity_state_mean,
      docked_count: s.stats.docked_count_mean,
      jam_density: s.stats.jam_density_mean,
      stationary_fraction: s.stats.stationary_fraction_mean,
      verdict: s.verdict,
    }));
    state.pairedEffects = Array.isArray(st.paired) ? st.paired : [];
    renderCompareTable();
    renderPairedEffects();
    updateTakeaway();
    hooks.renderRepro();
    return;
  }
  if (grouped) {
    const rows = [];
    for (const step of DEMO_STEPS) {
      const group = st.results.filter((r) => r.preset === step.key);
      if (group.length === 0) continue;
      const mean = meanResults(group);
      rows.push({
        label: step.label,
        n: group.length,
        verdict: verdictFor(mean),
        ...mean,
      });
    }
    state.compareRows = rows;
    state.pairedEffects = [];
    renderCompareTable();
    renderPairedEffects();
    updateTakeaway();
    hooks.renderRepro();
    return;
  }
  for (const r of st.results) {
    const verdict = r.verdict || verdictFor(r);
    const survived = verdict === 'Survives';
    upsertCompareRow({
      label: r.label,
      n: 1,
      distal_atp: r.distal_atp,
      ci_low: null,
      ci_high: null,
      survival_count: survived ? 1 : 0,
      survival_fraction: survived ? 1 : 0,
      survival_ci_low: null,
      survival_ci_high: null,
      motor_atp: r.motor_atp,
      attached_fraction: r.attached_fraction,
      mean_stress: r.mean_stress,
      mean_size: r.mean_size,
      fused: r.fused,
      fissioned: r.fissioned,
      nmj_health: r.nmj_health,
      dying_back: r.dying_back,
      mean_track_integrity: r.mean_track_integrity,
      break_fraction: r.break_fraction,
      activity_state: r.activity_state,
      docked_count: r.docked_count,
      jam_density: r.jam_density,
      stationary_fraction: r.stationary_fraction,
      mito_count: r.mito_count,
      verdict: verdict,
    });
    if (st.label === 'guided') {
      const index = demoStepForPreset(r.preset);
      if (index >= 0) {
        state.demo.done[index] = true;
        setDemoStep(Math.min(DEMO_STEPS.length, index + 1));
      }
    }
  }
  state.pairedEffects = [];
  renderPairedEffects();
  updateTakeaway();
  hooks.renderRepro();
}

function closeDemoStream() {
  if (state.demo.timer) {
    clearInterval(state.demo.timer);
    state.demo.timer = null;
  }
  if (state.demo.es) {
    state.demo.es.close();
    state.demo.es = null;
  }
}

async function pollDemo(id) {
  try {
    const st = await getJSON('/api/demo/' + encodeURIComponent(id));
    if (state.demo.id !== id) return;
    updateDemoProgressFromStatus(st);
    if (st.status === 'running') return;
    closeDemoStream();
    if (state.demo.applied === st.id) return;
    state.demo.applied = st.id;
    state.demo.running = false;
    setDemoBusy(false);
    applyDemoResults(st);
    await hooks.loadParams();
    await hooks.refreshHistory();
    hooks.renderAll();
    if (state.tab === 'runs') setTimeout(hooks.loadRuns, 300);
    if (st.status === 'done') {
      if (st.label === 'comparison' || st.label === 'validation') {
        const n = st.summaries && st.summaries[0] ? st.summaries[0].stats.n : DEMO_SEEDS;
        setStatus('demo-state', 'Key comparison complete: 4 scenarios, ' + n + ' seeds each.', 'ok');
      } else {
        setStatus('demo-state', 'Demo complete: ' + (st.current || st.label) + '.', 'ok');
      }
    } else if (st.status === 'cancelled') {
      setStatus('demo-state', 'Demo cancelled.', null);
    } else {
      setStatus('demo-state', 'Demo error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('demo-state', 'Demo status unavailable: ' + e.message, 'error');
  }
}

export function subscribeDemo(id) {
  closeDemoStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.demo.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateDemoProgress(p);
      if (p.phase === 'start') {
        hooks.resetView();
        setStatus('demo-state', 'Running ' + (p.current || 'step') + '...', null);
      }
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling covers completion */
  };
  state.demo.timer = setInterval(() => pollDemo(id), 600);
  pollDemo(id);
}

async function startDemoJob(steps, label) {
  if (state.demo.running) return;
  closeDemoStream();
  state.demo.id = null;
  state.demo.applied = null;
  try {
    setDemoBusy(true);
    const job = await postJSON('/api/demo', { label: label, steps: steps });
    state.demo.id = job.id;
    state.demo.mode = label;
    state.demo.label = label;
    subscribeDemo(job.id);
    setStatus('demo-state', 'Running ' + label + '...', null);
  } catch (e) {
    setDemoBusy(false);
    setStatus('demo-state', 'Demo failed to start: ' + e.message, 'error');
  }
}

function currentSeed() {
  const el = $('seed');
  const n = el ? parseInt(el.value, 10) : 1;
  return Number.isFinite(n) && n > 0 ? n : 1;
}

export function runGuidedStep(index) {
  if (index < 0 || index >= DEMO_STEPS.length || state.demo.running) return;
  const step = DEMO_STEPS[index];
  state.demo.index = index;
  setDemoStep(index);
  startDemoJob([{ label: step.label, preset: step.key, seed: currentSeed(), duration_s: DEMO_SECONDS, pace: DEMO_PACE }], 'guided');
}

export function startGuidedDemo() {
  if (state.demo.running) return;
  clearCompare();
  state.demo.done = [false, false, false, false];
  runGuidedStep(0);
}

export function runOneScenario(name, label) {
  if (state.demo.running) return;
  startDemoJob([{ label: label, preset: name, seed: currentSeed(), duration_s: DEMO_SECONDS, pace: DEMO_PACE }], 'single');
}

export function runComparison() {
  runComparisonSeeds(DEMO_SEEDS, 'comparison');
}

export function runValidationComparison() {
  if (state.demo.running) return;
  hooks.selectTab('live');
  runComparisonSeeds(10, 'validation');
}

function runComparisonSeeds(seeds, label) {
  if (state.demo.running) return;
  const base = currentSeed();
  const steps = [];
  for (const step of DEMO_STEPS) {
    for (let k = 0; k < seeds; k++) {
      steps.push({ label: step.label, preset: step.key, seed: base + k, duration_s: DEMO_SECONDS, pace: 0 });
    }
  }
  clearCompare();
  startDemoJob(steps, label);
  setStatus('demo-state', 'Running ' + label + ': 4 scenarios, ' + seeds + ' seeds each...', null);
}

export async function cancelDemo() {
  if (!state.demo.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.demo.id) + '/cancel', {});
    setStatus('demo-state', 'Cancelling...', null);
  } catch (e) {
    setStatus('demo-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export async function resetDemo() {
  if (state.demo.running) return;
  clearCompare();
  state.demo.done = [false, false, false, false];
  setDemoStep(0);
  try {
    await postJSON('/api/presets/baseline', {});
    const st = await postJSON('/api/control', { action: 'reset' });
    await hooks.loadParams();
    if (st && st.status) hooks.applyStatus(st.status);
    if (st && st.telemetry) hooks.applyTelemetry(st.telemetry);
    hooks.resetView();
    setStatus('demo-state', 'Demo reset to the baseline.', 'ok');
  } catch (e) {
    setStatus('demo-state', 'Reset failed: ' + e.message, 'error');
  }
}

export function downloadCompareCSV() {
  if (state.compareRows.length === 0) {
    setStatus('demo-state', 'No comparison rows to export yet.', 'error');
    return;
  }
  const num = (v) => (Number.isFinite(Number(v)) ? Number(v).toFixed(4) : '');
  const lines = ['scenario,n,distal_atp,ci_low,ci_high,survival_count,survival_fraction,survival_ci_low,survival_ci_high,motor_atp,attached_fraction,mean_stress,mean_size,fused,fissioned,nmj_health,dying_back,track_integrity,break_fraction,activity_state,docked_count,jam_density,stationary_fraction,verdict'];
  for (const r of state.compareRows) {
    lines.push([
      JSON.stringify(r.label),
      r.n || 1,
      num(r.distal_atp),
      num(r.ci_low),
      num(r.ci_high),
      r.survival_count == null ? '' : r.survival_count,
      num(r.survival_fraction),
      num(r.survival_ci_low),
      num(r.survival_ci_high),
      num(r.motor_atp),
      num(r.attached_fraction),
      num(r.mean_stress),
      num(r.mean_size),
      r.fused == null ? '' : r.fused,
      r.fissioned == null ? '' : r.fissioned,
      num(r.nmj_health),
      num(r.dying_back),
      num(r.mean_track_integrity),
      num(r.break_fraction),
      num(r.activity_state),
      r.docked_count == null ? '' : r.docked_count,
      num(r.jam_density),
      num(r.stationary_fraction),
      r.verdict,
    ].join(','));
  }
  const blob = new Blob([lines.join('\n') + '\n'], { type: 'text/csv' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = 'als-comparison.csv';
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function runPhaseMap() {
  if (state.demo.running) return;
  hooks.selectTab('experiments');
  hooks.applyExploreGroup('sweep');
  const values = {
    'sw-stmn2-min': '0.05',
    'sw-stmn2-max': '0.95',
    'sw-stmn2-steps': '5',
    'sw-snph-min': '0.05',
    'sw-snph-max': '0.95',
    'sw-snph-steps': '5',
    'sw-duration': '120',
    'sw-replicates': '5',
    'sw-mito': '800',
    'sw-seed': '7',
  };
  for (const [id, value] of Object.entries(values)) {
    const el = $(id);
    if (el) el.value = value;
  }
  const form = $('sweep-form');
  if (form) form.requestSubmit();
  const progress = $('sweep-progress');
  if (progress) progress.scrollIntoView({ block: 'center' });
}

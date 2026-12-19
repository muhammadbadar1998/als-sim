import { $, downloadText, fix, getJSON, hooks, setStatus, state } from './state.js';

function calibrationStatus(e) {
  const cur = Number(state.values[e.key]);
  if (!e.has_range || !Number.isFinite(cur)) {
    return { text: 'unverified', cls: 'cal-unknown' };
  }
  if (cur >= e.reference_min && cur <= e.reference_max) {
    return { text: 'in range', cls: 'cal-ok' };
  }
  return { text: 'outside range', cls: 'cal-bad' };
}

export function renderCalibration() {
  const body = $('calibration-body');
  if (!body) return;
  body.textContent = '';
  if (state.calibrationError) {
    setStatus('validation-state', 'Calibration unavailable: ' + state.calibrationError, 'error');
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 7;
    td.className = 'hint';
    td.textContent = 'Calibration unavailable.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  if (!state.calibration.length) {
    setStatus('validation-state', 'Loading calibration', null);
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 7;
    td.className = 'hint';
    td.textContent = 'No calibration data.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  setStatus('validation-state', state.calibration.length + ' parameters. None are validated biology.', null);
  for (const e of state.calibration) {
    const cur = Number(state.values[e.key]);
    const status = calibrationStatus(e);
    const tr = document.createElement('tr');
    const label = document.createElement('td');
    label.textContent = e.label + (e.unit ? ' (' + e.unit + ')' : '');
    tr.appendChild(label);
    const current = document.createElement('td');
    current.className = 'num';
    current.textContent = Number.isFinite(cur) ? String(cur) : '-';
    tr.appendChild(current);
    const target = document.createElement('td');
    target.textContent = e.target || '-';
    tr.appendChild(target);
    const evidence = document.createElement('td');
    evidence.className = 'num';
    evidence.textContent = e.evidence_class || '-';
    tr.appendChild(evidence);
    const range = document.createElement('td');
    range.className = 'num';
    range.textContent = e.has_range ? fix(e.reference_min, 2) + ' - ' + fix(e.reference_max, 2) : '-';
    tr.appendChild(range);
    const st = document.createElement('td');
    st.textContent = status.text;
    st.className = status.cls;
    tr.appendChild(st);
    const source = document.createElement('td');
    source.className = 'hint';
    source.textContent = e.source;
    tr.appendChild(source);
    body.appendChild(tr);
  }
  if (state.specs.length > 0) {
    hooks.buildParams();
  }
}

export async function loadCalibration() {
  try {
    const data = await getJSON('/api/calibration');
    state.calibration = data.entries || [];
    state.calibrationError = '';
    renderCalibration();
  } catch (e) {
    state.calibration = [];
    state.calibrationError = e.message;
    renderCalibration();
  }
}

function validationTargetText(t) {
  if (t.has_value && t.has_range) return fix(t.value, 2) + ' (' + fix(t.min, 2) + ' to ' + fix(t.max, 2) + ')';
  if (t.has_value) return fix(t.value, 2);
  if (t.has_range) return fix(t.min, 2) + ' to ' + fix(t.max, 2);
  return 'directional';
}

export function renderValidationTargets() {
  const body = $('validation-targets-body');
  if (!body) return;
  body.textContent = '';
  if (state.validationTargetsError) {
    setStatus('validation-targets-state', 'Validation targets unavailable: ' + state.validationTargetsError, 'error');
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 8;
    td.className = 'hint';
    td.textContent = 'Validation targets unavailable.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  if (!state.validationTargets.length) {
    setStatus('validation-targets-state', 'Loading validation targets', null);
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 8;
    td.className = 'hint';
    td.textContent = 'No validation targets loaded.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  setStatus('validation-targets-state', state.validationTargets.length + ' external targets. Click Run scorecard to evaluate active parameters.', null);
  const byID = state.scorecardByID || {};
  for (const t of state.validationTargets) {
    const tr = document.createElement('tr');
    const kind = t.target_kind || 'emergent';
    for (const value of [t.phenotype, kind, t.condition, validationTargetText(t), t.unit, t.evidence_class, t.source]) {
      const td = document.createElement('td');
      td.textContent = value || '-';
      if (value === t.source) td.className = 'hint';
      if (value === kind) td.className = kind === 'anchor' ? 'mono hint' : 'mono verdict-ok';
      tr.appendChild(td);
    }
    const sc = byID[t.id];
    const observed = document.createElement('td');
    if (sc && sc.has_observed) {
      observed.className = sc.status === 'pass' ? 'verdict-ok' : (sc.status === 'deviation' ? 'verdict-bad' : 'cal-unknown');
      observed.textContent = fix(sc.observed, 3) + ' (' + sc.status + ')';
    } else {
      observed.className = 'cal-unknown';
      observed.textContent = 'not measured';
    }
    tr.appendChild(observed);
    body.appendChild(tr);
  }
}

export async function loadValidationTargets() {
  try {
    const data = await getJSON('/api/validation');
    state.validationTargets = data.targets || [];
    state.validationTargetsError = '';
    renderValidationTargets();
  } catch (e) {
    state.validationTargets = [];
    state.validationTargetsError = e.message;
    renderValidationTargets();
  }
}

export async function runScorecard() {
  setStatus('validation-targets-state', 'Running calibration scorecard...', null);
  try {
    const res = await fetch('/api/validation/scorecard', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({ seeds: 2, duration_s: 20 }),
    });
    const card = await res.json();
    if (!res.ok) throw new Error(card.error || 'scorecard failed');
    const byID = {};
    for (const r of (card.rows || [])) {
      if (r.target && r.target.id) byID[r.target.id] = r;
    }
    state.scorecardByID = byID;
    renderValidationTargets();
    setStatus('validation-targets-state', 'Scorecard: ' + card.passed + '/' + card.total + ' passed (' + (card.anchors_passed || 0) + '/' + (card.anchors_total || 0) + ' anchors, ' + (card.emergent_passed || 0) + '/' + (card.emergent_total || 0) + ' emergent), ' + card.deviations + ' deviations (' + card.seeds + ' seeds, ' + card.duration_s + ' s).', card.deviations === 0 ? 'ok' : null);
  } catch (err) {
    setStatus('validation-targets-state', 'Scorecard failed: ' + (err.message || err), 'error');
  }
}

export async function runAutoCalibrate(apply) {
  setStatus('validation-targets-state', apply ? 'Applying auto-calibrated 10/10 parameters...' : 'Fitting parameters to 10/10 targets (4 anchors + 6 emergent)...', null);
  try {
    const res = await fetch('/api/validation/fit', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({ seeds: 2, duration_s: 20, apply: !!apply }),
    });
    const fit = await res.json();
    if (!res.ok) throw new Error(fit.error || 'auto-calibrate failed');
    const byID = {};
    for (const r of ((fit.after && fit.after.rows) || [])) {
      if (r.target && r.target.id) byID[r.target.id] = r;
    }
    state.scorecardByID = byID;
    if (apply) {
      await hooks.loadParams();
      hooks.syncQuickControls();
    }
    renderValidationTargets();
    setStatus('validation-targets-state',
      'Auto-calibrate: ' + fit.before.passed + '/' + fit.before.total + ' -> ' +
      fit.after.passed + '/' + fit.after.total + ' passed (' + (fit.after.anchors_passed || 0) + '/' + (fit.after.anchors_total || 0) + ' anchors, ' +
      (fit.after.emergent_passed || 0) + '/' + (fit.after.emergent_total || 0) + ' emergent, loss ' + fix(fit.loss_before, 2) +
      ' -> ' + fix(fit.loss_after, 2) + (apply ? ', applied to live runner' : '') + ').',
      fit.after.deviations === 0 ? 'ok' : null);
  } catch (err) {
    setStatus('validation-targets-state', 'Auto-calibrate failed: ' + (err.message || err), 'error');
  }
}

export function renderPairedBody(bodyId, effects) {
  const body = $(bodyId);
  if (!body) return;
  body.textContent = '';
  if (!Array.isArray(effects) || effects.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 5;
    td.className = 'hint';
    td.textContent = 'No paired effects yet.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  for (const p of effects) {
    const tr = document.createElement('tr');
    const label = document.createElement('td');
    label.textContent = p.label;
    tr.appendChild(label);
    const n = document.createElement('td');
    n.className = 'num';
    n.textContent = String(p.n);
    tr.appendChild(n);
    const diff = document.createElement('td');
    diff.className = 'num';
    diff.textContent = fix(p.mean_diff, 2);
    tr.appendChild(diff);
    const ci = document.createElement('td');
    ci.className = 'num';
    ci.textContent = '[' + fix(p.ci95_low, 2) + ', ' + fix(p.ci95_high, 2) + ']';
    tr.appendChild(ci);
    const pos = document.createElement('td');
    pos.className = 'num';
    pos.textContent = fix((Number(p.positive_fraction) || 0) * 100, 0) + '%';
    tr.appendChild(pos);
    body.appendChild(tr);
  }
}

export function renderRepro() {
  const body = $('repro-body');
  if (!body) return;
  body.textContent = '';
  const rows = state.compareRows;
  if (rows.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 10;
    td.className = 'hint';
    td.textContent = 'No comparison yet.';
    tr.appendChild(td);
    body.appendChild(tr);
    setStatus('repro-state', 'No validation data yet. Run a comparison or a sweep.', null);
  } else {
    setStatus('repro-state', 'Latest comparison: ' + rows.length + ' scenario' + (rows.length === 1 ? '' : 's') + '.', 'ok');
    for (const r of rows) {
      const tr = document.createElement('tr');
      const label = document.createElement('td');
      label.textContent = r.label;
      tr.appendChild(label);
      const n = document.createElement('td');
      n.className = 'num';
      n.textContent = String(r.n || 1);
      tr.appendChild(n);
      const mean = document.createElement('td');
      mean.className = 'num';
      mean.textContent = fix(r.distal_atp, 2);
      tr.appendChild(mean);
      const ci = document.createElement('td');
      ci.className = 'num';
      ci.textContent = r.n > 1 && Number.isFinite(Number(r.ci_low)) ? '[' + fix(r.ci_low, 2) + ', ' + fix(r.ci_high, 2) + ']' : '-';
      tr.appendChild(ci);
      const surv = document.createElement('td');
      surv.className = 'num';
      surv.textContent = Number.isFinite(Number(r.survival_fraction)) ? (Number(r.survival_count) || 0) + '/' + (r.n || 1) : '-';
      tr.appendChild(surv);
      const motorAtp = document.createElement('td');
      motorAtp.className = 'num';
      motorAtp.textContent = fix(r.motor_atp, 2);
      tr.appendChild(motorAtp);
      const attach = document.createElement('td');
      attach.className = 'num';
      attach.textContent = fix((Number(r.attached_fraction) || 0) * 100, 0) + '%';
      tr.appendChild(attach);
      const stress = document.createElement('td');
      stress.className = 'num';
      stress.textContent = fix(r.mean_stress, 4);
      tr.appendChild(stress);
      const size = document.createElement('td');
      size.className = 'num';
      size.textContent = fix(r.mean_size, 2);
      tr.appendChild(size);
      const verdict = document.createElement('td');
      verdict.textContent = r.verdict;
      verdict.className = r.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    }
  }
  const detail = $('repro-detail');
  const res = state.sweep.result;
  if (detail) {
    if (res) {
      const cfg = res.config || {};
      const cells = res.cells || [];
      const n = cells[0] && cells[0].stats ? cells[0].stats.n : (cfg.replicates || 0);
      const runs = cells.length * n;
      const wall = state.sweep.wallMs != null ? ' Wall time ' + fix(state.sweep.wallMs, 1) + ' s.' : '';
      detail.textContent = 'Latest sweep: ' + (cfg.stmn2_steps || 0) + ' x ' + (cfg.snph_steps || 0) + ' grid, ' + n + ' replicates, ' + runs + ' runs, threshold ' + fix(res.threshold || state.threshold, 2) + ' ATP.' + wall;
    } else {
      detail.textContent = '';
    }
  }
  hooks.renderBoundaryBody('validation-boundary-body', res ? res.boundary : []);
  renderPairedBody('validation-paired-body', state.pairedEffects);
}

export async function loadValidation() {
  if (state.specs.length === 0 || Object.keys(state.values).length === 0) {
    await hooks.loadParams();
  }
  if (!state.validationTargets.length && !state.validationTargetsError) {
    await loadValidationTargets();
  } else {
    renderValidationTargets();
  }
  if (state.calibration.length === 0 && !state.calibrationError) {
    await loadCalibration();
  } else {
    renderCalibration();
  }
  renderRepro();
}

export async function refreshValidation() {
  await hooks.loadParams();
  await loadValidationTargets();
  await loadCalibration();
  renderRepro();
}

export function downloadValidationReport() {
  const rows = state.compareRows;
  const res = state.sweep.result;
  if (rows.length === 0 && !res) {
    setStatus('repro-state', 'No validation data to report. Run a comparison or a sweep.', 'error');
    return;
  }
  const md = [];
  md.push('# ALS Axon Lab validation report');
  md.push('');
  md.push('Model observations, not validated biology. Generated ' + new Date().toISOString() + '.');
  md.push('');
  md.push('Distal ATP survival threshold: ' + fix(state.threshold, 2) + '. NMJ health threshold: 0.50.');
  md.push('');
  md.push('## Calibration');
  md.push('');
  md.push('| Parameter | Current | Target | Evidence class | Reference range | Status | Source |');
  md.push('|---|---:|---|---|---|---|---|');
  for (const e of state.calibration) {
    const cur = Number(state.values[e.key]);
    const status = calibrationStatus(e);
    md.push('| ' + e.label + (e.unit ? ' (' + e.unit + ')' : '') + ' | ' + (Number.isFinite(cur) ? String(cur) : '-') + ' | ' + (e.target || '-') + ' | ' + (e.evidence_class || '-') + ' | ' + (e.has_range ? fix(e.reference_min, 2) + ' - ' + fix(e.reference_max, 2) : '-') + ' | ' + status.text + ' | ' + e.source + ' |');
  }
  md.push('');
  md.push('## Reproducibility');
  md.push('');
  md.push('| Scenario | n | Mean ATP | 95% CI | Survival | Motor ATP | Attach | Stress | Size | Verdict |');
  md.push('|---|---:|---:|---|---:|---:|---:|---:|---:|---|');
  if (rows.length === 0) {
    md.push('| No comparison | - | - | - | - | - | - | - | - | - |');
  } else {
    for (const r of rows) {
      const ci = r.n > 1 && Number.isFinite(Number(r.ci_low)) ? '[' + fix(r.ci_low, 2) + ', ' + fix(r.ci_high, 2) + ']' : '-';
      const surv = Number.isFinite(Number(r.survival_fraction)) ? (Number(r.survival_count) || 0) + '/' + (r.n || 1) : '-';
      md.push('| ' + r.label + ' | ' + (r.n || 1) + ' | ' + fix(r.distal_atp, 2) + ' | ' + ci + ' | ' + surv + ' | ' + fix(r.motor_atp, 2) + ' | ' + fix((Number(r.attached_fraction) || 0) * 100, 0) + '% | ' + fix(r.mean_stress, 4) + ' | ' + fix(r.mean_size, 2) + ' | ' + r.verdict + ' |');
    }
  }
  md.push('');
  md.push('## Phase boundary');
  md.push('');
  md.push('| SNPH | STMN2 0.5 survival boundary | Bootstrap 95% CI | Status |');
  md.push('|---|---:|---|---|');
  const boundary = res ? res.boundary || [] : [];
  if (boundary.length === 0) {
    md.push('| No sweep | - | - | - |');
  } else {
    for (const p of boundary) {
      const ci = p.found && Number(p.bootstrap) > 0 ? '[' + fix(p.ci95_low, 2) + ', ' + fix(p.ci95_high, 2) + ']' : '-';
      md.push('| ' + fix(p.snph, 2) + ' | ' + (p.found ? fix(p.stmn2, 2) : '-') + ' | ' + ci + ' | ' + (p.found ? p.method : 'not crossed in grid') + ' |');
    }
  }
  md.push('');
  md.push('## Paired effects');
  md.push('');
  md.push('| Effect | n | Mean diff | 95% CI | Positive seeds |');
  md.push('|---|---:|---:|---|---:|');
  if (state.pairedEffects.length === 0) {
    md.push('| No paired effects | - | - | - | - |');
  } else {
    for (const p of state.pairedEffects) {
      md.push('| ' + p.label + ' | ' + p.n + ' | ' + fix(p.mean_diff, 2) + ' | [' + fix(p.ci95_low, 2) + ', ' + fix(p.ci95_high, 2) + '] | ' + fix((Number(p.positive_fraction) || 0) * 100, 0) + '% |');
    }
  }
  md.push('');
  md.push('## Limitations');
  md.push('');
  md.push('- The model is not clinically validated.');
  md.push('- Confidence intervals use Student t and assume independent seeds.');
  md.push('- The phase boundary is interpolated on the sampled grid.');
  md.push('- Paired effects use common random numbers across scenarios.');
  md.push('');
  downloadText('als-validation.md', md.join('\n'), 'text/markdown');
}

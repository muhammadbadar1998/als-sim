import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';
import { canvasPalette } from './theme.js';

function sweepConfig() {
  const value = (id) => parseFloat($(id).value);
  return {
    stmn2_min: value('sw-stmn2-min'),
    stmn2_max: value('sw-stmn2-max'),
    stmn2_steps: Math.round(value('sw-stmn2-steps')),
    snph_min: value('sw-snph-min'),
    snph_max: value('sw-snph-max'),
    snph_steps: Math.round(value('sw-snph-steps')),
    duration_s: value('sw-duration'),
    seed: Math.round(value('sw-seed')),
    mito_count: Math.round(value('sw-mito')),
    replicates: Math.round(value('sw-replicates')),
  };
}

export function setSweepBusy(busy) {
  state.sweep.running = busy;
  const start = $('btn-sweep');
  if (start) start.disabled = busy;
  const cancel = $('btn-sweep-cancel');
  if (cancel) cancel.hidden = !busy;
}

function sweepWallSeconds(st) {
  if (!st || !st.started) return null;
  const start = Date.parse(st.started);
  const end = st.finished ? Date.parse(st.finished) : Date.now();
  if (!Number.isFinite(start) || !Number.isFinite(end)) return null;
  return Math.max(0, (end - start) / 1000);
}

function updateSweepProgress(p) {
  if (!p) return;
  const bar = $('sweep-progress');
  if (bar) {
    bar.max = Math.max(1, p.total || 1);
    bar.value = p.done || 0;
  }
  if (p.status === 'done') {
    setStatus('sweep-state', 'Sweep complete: ' + p.done + ' runs.', 'ok');
    setSweepBusy(false);
  } else if (p.status === 'cancelled') {
    setStatus('sweep-state', 'Sweep cancelled.', null);
    setSweepBusy(false);
  } else if (p.status === 'error') {
    setStatus('sweep-state', 'Sweep error: ' + (p.error || 'unknown'), 'error');
    setSweepBusy(false);
  } else {
    const started = state.sweep.startedAt ? Date.parse(state.sweep.startedAt) : NaN;
    const elapsed = Number.isFinite(started) ? (Date.now() - started) / 1000 : NaN;
    let eta = '';
    if (Number.isFinite(elapsed) && p.done > 0 && p.total > p.done) {
      const per = elapsed / p.done;
      eta = ' ETA ' + Math.ceil(per * (p.total - p.done)) + ' s.';
    }
    setStatus('sweep-state', 'Running ' + p.done + ' of ' + p.total + ' runs.' + eta, null);
    setSweepBusy(true);
  }
}

function heatColor(atp) {
  const threshold = Math.max(0.1, Number(state.threshold) || 1.5);
  const v = Math.max(0, Number(atp) || 0);
  const red = [96, 42, 52];
  const amber = [217, 164, 65];
  const green = [70, 201, 154];
  let a = red;
  let b = amber;
  let f = Math.min(1, v / threshold);
  if (v > threshold) {
    a = amber;
    b = green;
    f = Math.min(1, (v - threshold) / threshold);
  }
  const r = Math.round(a[0] + (b[0] - a[0]) * f);
  const g = Math.round(a[1] + (b[1] - a[1]) * f);
  const bl = Math.round(a[2] + (b[2] - a[2]) * f);
  return 'rgb(' + r + ',' + g + ',' + bl + ')';
}

function survivalColor(p) {
  const v = Math.max(0, Math.min(1, Number(p) || 0));
  const red = [96, 42, 52];
  const amber = [217, 164, 65];
  const green = [70, 201, 154];
  const a = v <= 0.5 ? red : amber;
  const b = v <= 0.5 ? amber : green;
  const f = v <= 0.5 ? v / 0.5 : (v - 0.5) / 0.5;
  const r = Math.round(a[0] + (b[0] - a[0]) * f);
  const g = Math.round(a[1] + (b[1] - a[1]) * f);
  const bl = Math.round(a[2] + (b[2] - a[2]) * f);
  return 'rgb(' + r + ',' + g + ',' + bl + ')';
}

export function renderHeatData(cells) {
  const body = $('heat-data-body');
  if (!body) return;
  body.textContent = '';
  if (!cells || cells.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 12;
    td.className = 'hint';
    td.textContent = 'No sweep yet.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  const sorted = cells.slice().sort((a, b) => (a.stmn2 - b.stmn2) || (a.snph - b.snph));
  for (const c of sorted) {
    const st = c.stats || {};
    const n = Number(st.n) || Number(c.replicates) || 0;
    const tr = document.createElement('tr');
    const vals = [
      fix(c.stmn2, 2),
      fix(c.snph, 2),
      String(n),
      fix(c.distal_atp, 3),
      n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
      n > 0 ? (Number(st.survival_count) || 0) + '/' + n + ' (' + fix((Number(st.survival_fraction) || 0) * 100, 0) + '%)' : '-',
      n > 1 ? '[' + fix((Number(st.survival_ci95_low) || 0) * 100, 0) + '%, ' + fix((Number(st.survival_ci95_high) || 0) * 100, 0) + '%]' : '-',
      fix(st.motor_atp_mean, 2),
      fix((Number(st.attached_fraction_mean) || 0) * 100, 0) + '%',
      fix(st.mean_stress_mean, 4),
      fix(st.mean_size_mean, 2),
    ];
    for (const v of vals) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = v;
      tr.appendChild(td);
    }
    const ok = c.distal_atp >= state.threshold && c.nmj_health >= 0.5;
    const verdict = document.createElement('td');
    verdict.textContent = ok ? 'Survives' : 'Collapse';
    verdict.className = ok ? 'verdict-ok' : 'verdict-bad';
    tr.appendChild(verdict);
    body.appendChild(tr);
  }
}

export function renderBoundaryBody(bodyId, boundary) {
  const body = $(bodyId);
  if (!body) return;
  body.textContent = '';
  if (!Array.isArray(boundary) || boundary.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 4;
    td.className = 'hint';
    td.textContent = 'No sweep yet.';
    tr.appendChild(td);
    body.appendChild(tr);
    return;
  }
  for (const p of boundary) {
    const tr = document.createElement('tr');
    const snph = document.createElement('td');
    snph.className = 'num';
    snph.textContent = fix(p.snph, 2);
    const stmn2 = document.createElement('td');
    stmn2.className = 'num';
    stmn2.textContent = p.found ? fix(p.stmn2, 2) : '-';
    const ci = document.createElement('td');
    ci.className = 'num';
    ci.textContent = p.found && Number(p.bootstrap) > 0 ? '[' + fix(p.ci95_low, 2) + ', ' + fix(p.ci95_high, 2) + ']' : '-';
    const status = document.createElement('td');
    status.textContent = p.found ? p.method : 'not crossed in grid';
    status.className = p.found ? 'verdict-ok' : 'cal-unknown';
    tr.appendChild(snph);
    tr.appendChild(stmn2);
    tr.appendChild(ci);
    tr.appendChild(status);
    body.appendChild(tr);
  }
}

export function renderHeatmap(result) {
  const cv = $('heatmap');
  if (!cv) return;
  const pal = canvasPalette();
  const cfg = result.config || {};
  const cells = result.cells || [];
  const xs = Math.max(2, cfg.stmn2_steps || 2);
  const ys = Math.max(2, cfg.snph_steps || 2);
  cv.width = 520;
  cv.height = 420;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  renderHeatData(cells);
  renderBoundaryBody('boundary-body', result.boundary);
  if (cells.length === 0) {
    cv.setAttribute('aria-label', 'Phase diagram with no completed cells.');
    return;
  }
  const padL = 52;
  const padR = 14;
  const padT = 18;
  const padB = 42;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;
  const cw = gw / xs;
  const ch = gh / ys;
  const mode = state.sweep.mode === 'survival' ? 'survival' : 'mean';
  let above = 0;
  cells.forEach((c) => {
    const fx = (c.stmn2 - cfg.stmn2_min) / (cfg.stmn2_max - cfg.stmn2_min || 1);
    const fy = (c.snph - cfg.snph_min) / (cfg.snph_max - cfg.snph_min || 1);
    const xi = Math.round(fx * (xs - 1));
    const yi = (ys - 1) - Math.round(fy * (ys - 1));
    const x = padL + xi * cw;
    const y = padT + yi * ch;
    const st = c.stats || {};
    let fill;
    let label;
    let isAbove;
    if (mode === 'survival') {
      const frac = Number(st.survival_fraction) || 0;
      const n = Number(st.n) || 0;
      fill = survivalColor(frac);
      label = (Number(st.survival_count) || 0) + '/' + n;
      isAbove = frac >= 0.5;
    } else {
      fill = heatColor(c.distal_atp);
      label = fix(c.distal_atp, 2);
      isAbove = c.distal_atp >= state.threshold;
    }
    if (isAbove) above++;
    ctx.fillStyle = fill;
    ctx.fillRect(x, y, Math.ceil(cw), Math.ceil(ch));
    if (xs <= 8 && ys <= 8) {
      ctx.font = '12px ui-monospace, monospace';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      const tw = ctx.measureText(label).width;
      ctx.fillStyle = pal.cellBadgeBg;
      ctx.fillRect(x + cw / 2 - tw / 2 - 4, y + ch / 2 - 9, tw + 8, 18);
      ctx.fillStyle = pal.cellBadgeInk;
      ctx.fillText(label, x + cw / 2, y + ch / 2);
    }
    ctx.strokeStyle = pal.cellStroke;
    ctx.strokeRect(x, y, Math.ceil(cw), Math.ceil(ch));
  });

  ctx.fillStyle = pal.muted;
  ctx.font = '12px system-ui, sans-serif';
  ctx.textAlign = 'center';
  ctx.textBaseline = 'alphabetic';
  for (let x = 0; x < xs; x++) {
    const val = cfg.stmn2_min + ((cfg.stmn2_max - cfg.stmn2_min) * x) / Math.max(1, xs - 1);
    ctx.fillText(fix(val, 2), padL + (x + 0.5) * cw, cv.height - 22);
  }
  ctx.fillText('STMN2', padL + gw / 2, cv.height - 6);
  ctx.textAlign = 'right';
  for (let y = 0; y < ys; y++) {
    const val = cfg.snph_max - ((cfg.snph_max - cfg.snph_min) * y) / Math.max(1, ys - 1);
    ctx.fillText(fix(val, 2), padL - 8, padT + (y + 0.5) * ch + 4);
  }
  ctx.save();
  ctx.translate(14, padT + gh / 2);
  ctx.rotate(-Math.PI / 2);
  ctx.textAlign = 'center';
  ctx.fillText('SNPH anchor', 0, 0);
  ctx.restore();
  if (mode === 'survival') {
    cv.setAttribute('aria-label', 'Phase diagram of survival probability. ' + above + ' of ' + cells.length + ' cells at or above 0.50 survival.');
  } else {
    cv.setAttribute('aria-label', 'Phase diagram of distal NMJ ATP. ' + above + ' of ' + cells.length + ' cells at or above the ' + fix(state.threshold, 2) + ' ATP threshold.');
  }
}

function heatmapCellAt(ev) {
  const res = state.sweep && state.sweep.result;
  if (!res || !res.cells || res.cells.length === 0) return null;
  const cv = $('heatmap');
  const rect = cv.getBoundingClientRect();
  if (!rect.width || !rect.height) return null;
  const cfg = res.config || {};
  const xs = Math.max(2, cfg.stmn2_steps || 2);
  const ys = Math.max(2, cfg.snph_steps || 2);
  const padL = 52;
  const padR = 14;
  const padT = 18;
  const padB = 42;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;
  const cx = ((ev.clientX - rect.left) / rect.width) * cv.width;
  const cy = ((ev.clientY - rect.top) / rect.height) * cv.height;
  if (cx < padL || cx > padL + gw || cy < padT || cy > padT + gh) return null;
  const xi = Math.min(xs - 1, Math.max(0, Math.floor(((cx - padL) / gw) * xs)));
  const yi = Math.min(ys - 1, Math.max(0, Math.floor(((cy - padT) / gh) * ys)));
  let best = null;
  let bestDist = 1e9;
  for (const c of res.cells) {
    const fx = (c.stmn2 - cfg.stmn2_min) / (cfg.stmn2_max - cfg.stmn2_min || 1);
    const fy = (c.snph - cfg.snph_min) / (cfg.snph_max - cfg.snph_min || 1);
    const cxi = Math.round(fx * (xs - 1));
    const cyi = (ys - 1) - Math.round(fy * (ys - 1));
    const d = Math.abs(cxi - xi) + Math.abs(cyi - yi);
    if (d < bestDist) {
      bestDist = d;
      best = c;
    }
  }
  return best;
}

export function initHeatmapInspect() {
  const cv = $('heatmap');
  if (!cv) return;
  cv.addEventListener('mousemove', (ev) => {
    const c = heatmapCellAt(ev);
    if (!c) {
      setText($('heat-inspect'), 'Hover a cell for values. Click a cell to load into Live Lab.');
      return;
    }
    const st = c.stats || {};
    setText($('heat-inspect'), 'STMN2 ' + fix(c.stmn2, 2) + ' | SNPH ' + fix(c.snph, 2) + ' | ATP ' + fix(c.distal_atp, 2) + ' mM | survival ' + fix((Number(st.survival_fraction) || 0) * 100, 0) + '%');
  });
  cv.addEventListener('mouseleave', () => {
    setText($('heat-inspect'), 'Hover a cell for values. Click a cell to load into Live Lab.');
  });
  cv.addEventListener('click', async (ev) => {
    const c = heatmapCellAt(ev);
    if (!c) return;
    const release = 0.80 + (0.02 - 0.80) * Math.min(1, Math.max(0, c.snph));
    const patch = {
      stmn2: Number(c.stmn2.toFixed(2)),
      snph_anchor: Number(c.snph.toFixed(2)),
      snph_release: Number(release.toFixed(2)),
    };
    if (await hooks.applyParams(patch, 'live-state', 'Loaded STMN2 ' + fix(patch.stmn2, 2) + ', SNPH ' + fix(patch.snph_anchor, 2) + ' from phase map.')) {
      Object.assign(state.values, patch);
      hooks.buildParams();
      hooks.syncQuickControls();
      hooks.selectTab('live');
    }
  });
}

async function pollSweep(id) {
  try {
    const st = await getJSON('/api/sweep/' + encodeURIComponent(id));
    if (st.status === 'running') {
      if (st.started) state.sweep.startedAt = st.started;
      updateSweepProgress({ status: 'running', done: st.done, total: st.total });
      return;
    }
    if (st.status === 'done' && !st.result) {
      updateSweepProgress({ status: 'done', done: st.done, total: st.total });
      return;
    }
    if (state.sweep.timer) {
      clearInterval(state.sweep.timer);
      state.sweep.timer = null;
    }
    if (state.sweep.es) {
      state.sweep.es.close();
      state.sweep.es = null;
    }
    state.sweep.wallMs = sweepWallSeconds(st);
    if (st.status === 'done') {
      updateSweepProgress({ status: 'done', done: st.done, total: st.total });
      if (st.result) {
        state.sweep.result = st.result;
        renderHeatmap(st.result);
      }
      const link = $('csv-link');
      if (link) {
        link.href = '/api/sweep/' + encodeURIComponent(id) + '/export.csv';
        link.hidden = false;
      }
      const runs = $('runs-csv-link');
      if (runs) {
        runs.href = '/api/sweep/' + encodeURIComponent(id) + '/runs.csv';
        runs.hidden = false;
      }
      hooks.renderRepro();
      if (state.tab === 'runs') setTimeout(hooks.loadRuns, 300);
    } else if (st.status === 'cancelled') {
      updateSweepProgress({ status: 'cancelled', done: st.done, total: st.total });
      const link = $('csv-link');
      if (link) link.hidden = true;
      const runs = $('runs-csv-link');
      if (runs) runs.hidden = true;
      hooks.renderRepro();
    } else {
      updateSweepProgress({ status: 'error', done: st.done, total: st.total, error: st.error });
    }
  } catch (e) {
    setStatus('sweep-state', 'Sweep status unavailable: ' + e.message, 'error');
  }
}

export function subscribeSweep(id) {
  if (state.sweep.es) state.sweep.es.close();
  if (state.sweep.timer) clearInterval(state.sweep.timer);
  const es = new EventSource('/api/sweep/' + encodeURIComponent(id) + '/events');
  state.sweep.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      updateSweepProgress(JSON.parse(ev.data));
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling below covers completion */
  };
  state.sweep.timer = setInterval(() => pollSweep(id), 700);
  pollSweep(id);
}

export async function startSweep(ev) {
  ev.preventDefault();
  if (state.sweep.running) return;
  const link = $('csv-link');
  if (link) link.hidden = true;
  const runsLink = $('runs-csv-link');
  if (runsLink) runsLink.hidden = true;
  state.sweep.result = null;
  state.sweep.wallMs = null;
  state.sweep.startedAt = null;
  renderHeatData([]);
  renderBoundaryBody('boundary-body', []);
  const bar = $('sweep-progress');
  if (bar) {
    bar.value = 0;
    bar.max = 1;
  }
  setStatus('sweep-state', 'Starting sweep', null);
  setSweepBusy(true);
  try {
    const job = await postJSON('/api/sweep', sweepConfig());
    state.sweep.id = job.id;
    subscribeSweep(job.id);
  } catch (e) {
    setSweepBusy(false);
    setStatus('sweep-state', 'Sweep failed to start: ' + e.message, 'error');
  }
}

export async function cancelSweep() {
  if (!state.sweep.id || !state.sweep.running) return;
  try {
    await postJSON('/api/sweep/' + encodeURIComponent(state.sweep.id) + '/cancel', {});
    setStatus('sweep-state', 'Cancelling sweep...', null);
  } catch (e) {
    setStatus('sweep-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export function updateThresholdLabels() {
  if (state.sweep.mode === 'survival') {
    setText($('heat-left'), 'All collapse');
    setText($('heat-right'), 'All survive');
    setText($('heat-threshold-label'), '0.50 survival boundary');
  } else {
    setText($('heat-left'), 'Starving');
    setText($('heat-right'), 'Survives');
    setText($('heat-threshold-label'), 'threshold ' + fix(state.threshold, 2) + ' ATP');
  }
  const note = document.querySelector('.model-note');
  if (note) {
    note.textContent = 'Model observation, not validated biology. Verdict: distal ATP at or above ' + fix(state.threshold, 2) + ' and NMJ health at or above 0.50.';
  }
  if (state.sweep.result) renderHeatmap(state.sweep.result);
}

export function setHeatMode(mode) {
  state.sweep.mode = mode === 'survival' ? 'survival' : 'mean';
  document.querySelectorAll('[data-heat-mode]').forEach((b) => {
    b.classList.toggle('is-active', b.dataset.heatMode === state.sweep.mode);
  });
  updateThresholdLabels();
}

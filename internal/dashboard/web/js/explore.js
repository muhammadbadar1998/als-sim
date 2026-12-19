import { $, RUN_KIND_ABLATION, emptyBody, fix, getJSON, hooks, postJSON, setStatus, state } from './state.js';
import { applyDemoResults, subscribeDemo, updateDemoProgressFromStatus } from './demo.js';
import { canvasPalette } from './theme.js';

const EXPLORE_GROUPS = ['sweep', 'ablation', 'sensitivity', 'energy', 'scope', 'confirmation', 'discovery'];

export function exploreFromHash() {
  const m = /#explore-([a-z]+)/.exec(location.hash || '');
  return m && EXPLORE_GROUPS.includes(m[1]) ? m[1] : null;
}

export function applyExploreGroup(name) {
  if (!EXPLORE_GROUPS.includes(name)) name = 'sweep';
  state.explore = name;
  document.querySelectorAll('.explore-group').forEach((g) => {
    g.hidden = g.dataset.exploreGroup !== name;
  });
  document.querySelectorAll('[data-explore]').forEach((b) => {
    b.setAttribute('aria-pressed', b.dataset.explore === name ? 'true' : 'false');
  });
}

export function initExploreChips() {
  document.querySelectorAll('[data-explore]').forEach((b) => {
    b.addEventListener('click', () => {
      applyExploreGroup(b.dataset.explore);
      const hash = '#explore-' + b.dataset.explore;
      if (location.hash !== hash) location.hash = hash;
    });
  });
  applyExploreGroup(exploreFromHash() || state.explore);
  window.addEventListener('hashchange', () => {
    const h = exploreFromHash();
    if (h) {
      if (state.tab !== 'experiments') hooks.selectTab('experiments');
      applyExploreGroup(h);
    }
  });
}

export function setEDALinks(runId) {
  state.eda.runId = runId || null;
  const links = [
    ['eda-summary-csv', runId ? '/api/runs/' + encodeURIComponent(runId) + '/eda.csv' : null],
    ['eda-runs-csv', runId ? '/api/runs/' + encodeURIComponent(runId) + '/runs.csv' : null],
    ['eda-report', runId ? '/api/runs/' + encodeURIComponent(runId) + '/eda.md' : null],
  ];
  for (const [id, href] of links) {
    const el = $(id);
    if (!el) continue;
    if (href) {
      el.href = href;
      el.hidden = false;
    } else {
      el.removeAttribute('href');
      el.hidden = true;
    }
  }
}

async function refreshEDALinks(attempts) {
  const tries = Math.max(1, attempts || 20);
  for (let i = 0; i < tries; i++) {
    try {
      const r = await fetch('/api/eda/latest', { headers: { Accept: 'application/json' } });
      if (r.status === 204 || !r.ok) {
        if (i < tries - 1) await new Promise((resolve) => setTimeout(resolve, 300));
        continue;
      }
      const rec = await r.json();
      if (rec && rec.eda) {
        if (!state.eda.result) state.eda.result = rec.eda;
        setEDALinks(rec.id);
        renderEDA();
        return;
      }
    } catch (e) {
      /* keep the current links while the store catches up */
    }
    await new Promise((resolve) => setTimeout(resolve, 300));
  }
}

export async function loadExplore() {
  if (!state.grid.loaded) {
    state.grid.loaded = true;
    state.horizon.loaded = true;
    loadGridAndHorizon();
    loadConfirmation();
    loadGlycolysis();
    loadScope();
  }
  if (state.eda.loaded || state.eda.running) {
    renderEDA();
    return;
  }
  state.eda.loaded = true;
  try {
    const r = await fetch('/api/eda/latest', { headers: { Accept: 'application/json' } });
    if (r.status === 204 || !r.ok) {
      renderEDA();
      return;
    }
    const rec = await r.json();
    if (rec && rec.kind === RUN_KIND_ABLATION && rec.eda) {
      state.eda.result = rec.eda;
      setEDALinks(rec.id);
    }
    renderEDA();
  } catch (e) {
    setStatus('eda-state', 'Explore data unavailable: ' + e.message, 'error');
    renderEDA();
  }
}

function edaScenarios(res) {
  const out = [];
  const seen = new Set();
  for (const g of res.groups || []) {
    if (!seen.has(g.scenario)) {
      seen.add(g.scenario);
      out.push({ key: g.scenario, label: g.scenario_label || g.scenario });
    }
  }
  return out;
}

export function renderEDA() {
  const res = state.eda.result;
  const groups = res && Array.isArray(res.groups) ? res.groups : [];
  const hint = $('eda-groups-hint');
  if (groups.length === 0) {
    emptyBody('eda-ablation-body', 10, 'No ablation yet.');
    emptyBody('eda-delta-body', 6, 'No ablation yet.');
    emptyBody('eda-ttt-body', 6, 'No ablation yet.');
    emptyBody('eda-correlation-body', 3, 'No ablation yet.');
    if (hint) hint.textContent = 'No results yet.';
    const sel = $('eda-scenario');
    if (sel) {
      sel.textContent = '';
      const opt = document.createElement('option');
      opt.value = '';
      opt.textContent = 'No ablation yet';
      sel.appendChild(opt);
    }
    drawEDADistribution();
    if (!state.eda.running) setStatus('eda-state', 'No ablation yet. Run the ablation to characterize each mechanism.', null);
    return;
  }

  if (hint) hint.textContent = (res.runs || groups.length) + ' runs, threshold ' + fix(res.threshold || state.threshold, 2) + ' ATP.';
  const sel = $('eda-scenario');
  if (sel) {
    const scenarios = edaScenarios(res);
    if (sel.options.length === 0 || sel.options.length !== scenarios.length) {
      sel.textContent = '';
      for (const s of scenarios) {
        const opt = document.createElement('option');
        opt.value = s.key;
        opt.textContent = s.label;
        sel.appendChild(opt);
      }
    }
    if (!scenarios.some((s) => s.key === state.eda.scenario)) {
      state.eda.scenario = scenarios.length ? scenarios[0].key : '';
    }
    sel.value = state.eda.scenario;
  }

  const ablationBody = $('eda-ablation-body');
  if (ablationBody) {
    ablationBody.textContent = '';
    for (const g of groups) {
      const st = g.stats || {};
      const q = g.distal_atp_quantiles || {};
      const n = Number(st.n) || 0;
      const tr = document.createElement('tr');
      const vals = [
        g.config_label || g.config,
        g.scenario_label || g.scenario,
        String(n),
        fix(st.distal_atp_mean, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n + ' (' + fix((Number(st.survival_fraction) || 0) * 100, 0) + '%)' : '-',
        fix(q.p10, 2),
        fix(q.p50, 2),
        fix(q.p90, 2),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      const verdict = document.createElement('td');
      verdict.textContent = g.verdict;
      verdict.className = g.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      ablationBody.appendChild(tr);
    }
  }

  const deltaBody = $('eda-delta-body');
  if (deltaBody) {
    deltaBody.textContent = '';
    if (!res.deltas || res.deltas.length === 0) {
      emptyBody('eda-delta-body', 6, 'No configuration deltas yet.');
    } else {
      for (const d of res.deltas) {
        const tr = document.createElement('tr');
        const vals = [
          (d.config_label || d.config) + ' - all mechanisms',
          d.scenario_label || d.scenario,
          String(d.n || 0),
          (Number(d.mean_diff) >= 0 ? '+' : '') + fix(d.mean_diff, 2),
          '[' + fix(d.ci95_low, 2) + ', ' + fix(d.ci95_high, 2) + ']',
          fix((Number(d.positive_fraction) || 0) * 100, 0) + '%',
        ];
        for (const v of vals) {
          const td = document.createElement('td');
          td.className = 'num';
          td.textContent = v;
          tr.appendChild(td);
        }
        deltaBody.appendChild(tr);
      }
    }
  }

  const tttBody = $('eda-ttt-body');
  if (tttBody) {
    tttBody.textContent = '';
    for (const g of groups) {
      const q = g.time_to_threshold_quantiles || {};
      const tr = document.createElement('tr');
      const vals = [
        g.config_label || g.config,
        g.scenario_label || g.scenario,
        fix(q.p10, 1),
        fix(q.p50, 1),
        fix(q.p90, 1),
        fix((Number(g.crossed_fraction) || 0) * 100, 0) + '%',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      tttBody.appendChild(tr);
    }
  }

  const corrBody = $('eda-correlation-body');
  if (corrBody) {
    corrBody.textContent = '';
    if (!res.correlations || res.correlations.length === 0) {
      emptyBody('eda-correlation-body', 3, 'No correlations yet.');
    } else {
      for (const c of res.correlations) {
        const tr = document.createElement('tr');
        const label = document.createElement('td');
        label.textContent = c.label || c.observable;
        tr.appendChild(label);
        const n = document.createElement('td');
        n.className = 'num';
        n.textContent = String(c.n || 0);
        tr.appendChild(n);
        const r = document.createElement('td');
        r.className = 'num';
        r.textContent = fix(c.r, 3);
        tr.appendChild(r);
        corrBody.appendChild(tr);
      }
    }
  }

  drawEDADistribution();
  if (!state.eda.running) {
    setStatus('eda-state', 'Ablation complete: ' + (res.runs || groups.length) + ' runs.', 'ok');
  }
}

export function drawEDADistribution() {
  const cv = $('eda-distribution');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 260;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.eda.result;
  const groups = (res && Array.isArray(res.groups) ? res.groups : []).filter((g) => g.scenario === state.eda.scenario);
  if (groups.length === 0) {
    ctx.fillStyle = pal.muted;
    ctx.font = '14px system-ui, sans-serif';
    ctx.fillText('No ablation yet.', 16, 28);
    cv.setAttribute('aria-label', 'Distal ATP distribution with no completed ablation.');
    return;
  }
  const threshold = Math.max(0.1, Number(state.threshold) || 1.5);
  let max = threshold * 1.2;
  for (const g of groups) {
    const q = g.distal_atp_quantiles || {};
    if (Number(q.p90) > max) max = Number(q.p90);
    if (Number(g.stats?.distal_atp_mean) > max) max = Number(g.stats.distal_atp_mean);
  }
  const left = 190;
  const right = 24;
  const top = 18;
  const bottom = 28;
  const plotW = cv.width - left - right;
  const rowH = (cv.height - top - bottom) / groups.length;
  const x = (v) => left + (Math.max(0, Number(v) || 0) / max) * plotW;
  const thresholdX = x(threshold);
  ctx.strokeStyle = pal.jamLine;
  ctx.lineWidth = 2;
  ctx.beginPath();
  ctx.moveTo(thresholdX, top - 4);
  ctx.lineTo(thresholdX, cv.height - bottom + 4);
  ctx.stroke();
  ctx.fillStyle = pal.muted;
  ctx.font = '12px system-ui, sans-serif';
  ctx.fillText('threshold ' + fix(threshold, 2), thresholdX + 6, cv.height - 8);
  groups.forEach((g, i) => {
    const q = g.distal_atp_quantiles || {};
    const y = top + rowH * i + rowH / 2;
    ctx.fillStyle = pal.ink;
    ctx.font = '13px system-ui, sans-serif';
    ctx.textAlign = 'right';
    ctx.fillText(g.config_label || g.config, left - 12, y + 4);
    ctx.textAlign = 'left';
    ctx.fillStyle = pal.atpLine;
    ctx.fillRect(x(q.p10), y - 7, Math.max(2, x(q.p90) - x(q.p10)), 14);
    ctx.fillStyle = pal.ink;
    ctx.fillRect(x(q.p50) - 1, y - 11, 2, 22);
    ctx.fillStyle = pal.muted;
    ctx.font = '12px ui-monospace, monospace';
    ctx.fillText(fix(q.p10, 2) + ' / ' + fix(q.p50, 2) + ' / ' + fix(q.p90, 2), x(q.p90) + 8, y + 4);
  });
  cv.setAttribute('aria-label', 'Distal ATP distribution for ' + (groups[0].scenario_label || groups[0].scenario) + '. Bars show p10 to p90 with a median tick; the amber line is the survival threshold ' + fix(threshold, 2) + ' ATP.');
}

function updateEDAProgress(p) {
  if (!p) return;
  const bar = $('eda-progress');
  const label = $('eda-progress-label');
  const total = Math.max(1, Number(p.total) || 1);
  const done = Math.max(0, Number(p.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

export function closeEDAStream() {
  if (state.eda.timer) {
    clearInterval(state.eda.timer);
    state.eda.timer = null;
  }
  if (state.eda.es) {
    state.eda.es.close();
    state.eda.es = null;
  }
}

function applyEDAResults(st) {
  if (!st || !st.eda) return;
  if (Array.isArray(st.results) && st.results[0] && Number.isFinite(Number(st.results[0].threshold))) {
    state.threshold = Number(st.results[0].threshold);
    hooks.updateThresholdLabels();
  }
  state.eda.result = st.eda;
  renderEDA();
}

async function pollEDA(id) {
  try {
    const st = await getJSON('/api/demo/' + encodeURIComponent(id));
    if (state.eda.id !== id) return;
    updateEDAProgress(st);
    if (st.status === 'running') return;
    closeEDAStream();
    if (state.eda.applied === st.id) return;
    state.eda.applied = st.id;
    state.eda.running = false;
    hooks.setDemoBusy(false);
    applyEDAResults(st);
    if (st.status === 'done') {
      setStatus('eda-state', 'Ablation complete: ' + (st.total || st.done || 0) + ' runs.', 'ok');
      refreshEDALinks();
      if (state.tab === 'runs') setTimeout(hooks.loadRuns, 300);
    } else if (st.status === 'cancelled') {
      setStatus('eda-state', 'Ablation cancelled.', null);
    } else {
      setStatus('eda-state', 'Ablation error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('eda-state', 'Ablation status unavailable: ' + e.message, 'error');
  }
}

export function subscribeEDA(id) {
  closeEDAStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.eda.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateEDAProgress(p);
      if (p.phase === 'start') setStatus('eda-state', 'Running ' + (p.current || 'ablation') + '...', null);
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling covers completion */
  };
  state.eda.timer = setInterval(() => pollEDA(id), 600);
  pollEDA(id);
}

export async function startAblation(ev) {
  if (ev) ev.preventDefault();
  if (state.eda.running || state.demo.running) return;
  const seeds = Math.min(20, Math.max(1, parseInt($('eda-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('eda-duration').value) || 120));
  const baseSeed = Math.max(1, parseInt($('eda-seed').value, 10) || 1);
  closeEDAStream();
  state.eda.id = null;
  state.eda.applied = null;
  state.eda.result = null;
  state.eda.loaded = true;
  setEDALinks(null);
  renderEDA();
  try {
    hooks.setDemoBusy(true);
    state.eda.running = true;
    const job = await postJSON('/api/eda/ablation', { seeds: seeds, base_seed: baseSeed, duration_s: duration });
    state.eda.id = job.id;
    subscribeEDA(job.id);
    setStatus('eda-state', 'Running ablation: 5 configurations, 4 scenarios, ' + seeds + ' seeds each...', null);
  } catch (e) {
    state.eda.running = false;
    hooks.setDemoBusy(false);
    setStatus('eda-state', 'Ablation failed to start: ' + e.message, 'error');
  }
}

export async function cancelAblation() {
  if (!state.eda.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.eda.id) + '/cancel', {});
    setStatus('eda-state', 'Cancelling ablation...', null);
  } catch (e) {
    setStatus('eda-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export function renderSensitivity() {
  const body = $('sens-body');
  if (!body) return;
  const res = state.sens.result;
  const effects = res && Array.isArray(res.effects) ? res.effects : [];
  body.textContent = '';
  if (effects.length === 0) {
    emptyBody('sens-body', 12, 'No sensitivity run yet.');
    if (!state.sens.running) setStatus('sens-state', 'No sensitivity run yet.', null);
    return;
  }
  effects.forEach((e, i) => {
    const tr = document.createElement('tr');
    const vals = [
      String(i + 1),
      e.label + (e.unit ? ' (' + e.unit + ')' : ''),
      e.evidence_class || '-',
      fix(e.low, 4),
      fix(e.base, 4),
      fix(e.high, 4),
      fix(e.mean_low, 2),
      fix(e.mean_base, 2),
      fix(e.mean_high, 2),
      (Number(e.effect) >= 0 ? '+' : '') + fix(e.effect, 2),
      fix(e.per_unit, 3),
      fix((Number(e.survival_low) || 0) * 100, 0) + '/' + fix((Number(e.survival_base) || 0) * 100, 0) + '/' + fix((Number(e.survival_high) || 0) * 100, 0) + '%',
    ];
    for (const v of vals) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = v;
      tr.appendChild(td);
    }
    body.appendChild(tr);
  });
  if (!state.sens.running) {
    setStatus('sens-state', 'Sensitivity complete: ' + (res.runs || 0) + ' runs, ' + effects.length + ' parameters.', 'ok');
  }
}

function updateSensProgress(p) {
  if (!p) return;
  const bar = $('sens-progress');
  const label = $('sens-progress-label');
  const total = Math.max(1, Number(p.total) || 1);
  const done = Math.max(0, Number(p.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

function closeSensStream() {
  if (state.sens.timer) {
    clearInterval(state.sens.timer);
    state.sens.timer = null;
  }
  if (state.sens.es) {
    state.sens.es.close();
    state.sens.es = null;
  }
}

function applySensResults(st) {
  if (!st || !st.sensitivity) return;
  state.sens.result = st.sensitivity;
  renderSensitivity();
}

async function pollSens(id) {
  try {
    const st = await getJSON('/api/demo/' + encodeURIComponent(id));
    if (state.sens.id !== id) return;
    updateSensProgress(st);
    if (st.status === 'running') return;
    closeSensStream();
    if (state.sens.applied === st.id) return;
    state.sens.applied = st.id;
    state.sens.running = false;
    hooks.setDemoBusy(false);
    applySensResults(st);
    if (st.status === 'done') {
      setStatus('sens-state', 'Sensitivity complete: ' + (st.total || st.done || 0) + ' runs.', 'ok');
    } else if (st.status === 'cancelled') {
      setStatus('sens-state', 'Sensitivity cancelled.', null);
    } else {
      setStatus('sens-state', 'Sensitivity error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('sens-state', 'Sensitivity status unavailable: ' + e.message, 'error');
  }
}

function subscribeSens(id) {
  closeSensStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.sens.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateSensProgress(p);
      if (p.phase === 'start') setStatus('sens-state', 'Running ' + (p.current || 'sensitivity') + '...', null);
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling covers completion */
  };
  state.sens.timer = setInterval(() => pollSens(id), 600);
  pollSens(id);
}

export async function startSensitivity(ev) {
  if (ev) ev.preventDefault();
  if (state.sens.running || state.eda.running || state.demo.running) return;
  const seeds = Math.min(4, Math.max(1, parseInt($('sens-seeds').value, 10) || 3));
  const duration = Math.min(600, Math.max(1, parseFloat($('sens-duration').value) || 120));
  const baseSeed = Math.max(1, parseInt($('sens-seed').value, 10) || 1);
  closeSensStream();
  state.sens.id = null;
  state.sens.applied = null;
  state.sens.result = null;
  renderSensitivity();
  try {
    hooks.setDemoBusy(true);
    state.sens.running = true;
    const job = await postJSON('/api/sensitivity', { seeds: seeds, base_seed: baseSeed, duration_s: duration });
    state.sens.id = job.id;
    subscribeSens(job.id);
    setStatus('sens-state', 'Running sensitivity: live parameters at low/base/high, ' + seeds + ' seeds each...', null);
  } catch (e) {
    state.sens.running = false;
    hooks.setDemoBusy(false);
    setStatus('sens-state', 'Sensitivity failed to start: ' + e.message, 'error');
  }
}

export async function cancelSensitivity() {
  if (!state.sens.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.sens.id) + '/cancel', {});
    setStatus('sens-state', 'Cancelling sensitivity...', null);
  } catch (e) {
    setStatus('sens-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export function renderGlobalSensitivity() {
  const body = $('sens-global-body');
  if (!body) return;
  const res = state.sensGlobal.result;
  const effects = res && Array.isArray(res.effects) ? res.effects : [];
  body.textContent = '';
  if (effects.length === 0) {
    emptyBody('sens-global-body', 5, 'No global sensitivity run yet.');
    if (!state.sensGlobal.running) setStatus('sens-global-state', 'No global sensitivity run yet.', null);
    return;
  }
  effects.forEach((e, i) => {
    const tr = document.createElement('tr');
    const vals = [
      String(i + 1),
      e.label + (e.unit ? ' (' + e.unit + ')' : ''),
      e.evidence_class || '-',
      fix(e.pearson, 3),
      fix(e.spearman, 3),
    ];
    for (const v of vals) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = v;
      tr.appendChild(td);
    }
    body.appendChild(tr);
  });
  if (!state.sensGlobal.running) {
    setStatus('sens-global-state', 'Global sensitivity complete: ' + (res.samples || res.runs || 0) + ' samples, ' + effects.length + ' parameters.', 'ok');
  }
}

function updateGlobalProgress(p) {
  if (!p) return;
  const bar = $('sens-global-progress');
  const label = $('sens-global-progress-label');
  const total = Math.max(1, Number(p.total) || 1);
  const done = Math.max(0, Number(p.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

function closeGlobalStream() {
  if (state.sensGlobal.timer) {
    clearInterval(state.sensGlobal.timer);
    state.sensGlobal.timer = null;
  }
  if (state.sensGlobal.es) {
    state.sensGlobal.es.close();
    state.sensGlobal.es = null;
  }
}

function applyGlobalResults(st) {
  if (!st || !st.global_sensitivity) return;
  state.sensGlobal.result = st.global_sensitivity;
  renderGlobalSensitivity();
}

async function pollGlobal(id) {
  try {
    const st = await getJSON('/api/demo/' + encodeURIComponent(id));
    if (state.sensGlobal.id !== id) return;
    updateGlobalProgress(st);
    if (st.status === 'running') return;
    closeGlobalStream();
    if (state.sensGlobal.applied === st.id) return;
    state.sensGlobal.applied = st.id;
    state.sensGlobal.running = false;
    hooks.setDemoBusy(false);
    applyGlobalResults(st);
    if (st.status === 'done') {
      setStatus('sens-global-state', 'Global sensitivity complete: ' + (st.total || st.done || 0) + ' samples.', 'ok');
    } else if (st.status === 'cancelled') {
      setStatus('sens-global-state', 'Global sensitivity cancelled.', null);
    } else {
      setStatus('sens-global-state', 'Global sensitivity error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('sens-global-state', 'Global sensitivity status unavailable: ' + e.message, 'error');
  }
}

function subscribeGlobal(id) {
  closeGlobalStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.sensGlobal.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateGlobalProgress(p);
      if (p.phase === 'start') setStatus('sens-global-state', 'Running ' + (p.current || 'global sensitivity') + '...', null);
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling covers completion */
  };
  state.sensGlobal.timer = setInterval(() => pollGlobal(id), 600);
  pollGlobal(id);
}

export async function startGlobalSensitivity(ev) {
  if (ev) ev.preventDefault();
  if (state.sensGlobal.running || state.sens.running || state.eda.running || state.demo.running) return;
  const samples = Math.min(128, Math.max(16, parseInt($('sens-global-samples').value, 10) || 64));
  const duration = Math.min(600, Math.max(1, parseFloat($('sens-global-duration').value) || 120));
  const baseSeed = Math.max(1, parseInt($('sens-global-seed').value, 10) || 1);
  closeGlobalStream();
  state.sensGlobal.id = null;
  state.sensGlobal.applied = null;
  state.sensGlobal.result = null;
  renderGlobalSensitivity();
  try {
    hooks.setDemoBusy(true);
    state.sensGlobal.running = true;
    const job = await postJSON('/api/sensitivity/global', { samples: samples, base_seed: baseSeed, duration_s: duration });
    state.sensGlobal.id = job.id;
    subscribeGlobal(job.id);
    setStatus('sens-global-state', 'Running global sensitivity: ' + samples + ' Latin hypercube samples...', null);
  } catch (e) {
    state.sensGlobal.running = false;
    hooks.setDemoBusy(false);
    setStatus('sens-global-state', 'Global sensitivity failed to start: ' + e.message, 'error');
  }
}

export async function cancelGlobalSensitivity() {
  if (!state.sensGlobal.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.sensGlobal.id) + '/cancel', {});
    setStatus('sens-global-state', 'Cancelling global sensitivity...', null);
  } catch (e) {
    setStatus('sens-global-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export function renderSobol() {
  const body = $('sens-sobol-body');
  if (!body) return;
  const res = state.sobol.result;
  const effects = res && Array.isArray(res.effects) ? res.effects : [];
  const caption = $('sens-sobol-caption');
  if (caption) caption.textContent = 'Parameter set: ' + (res && res.group ? res.group : 'mechanics') + '.';
  body.textContent = '';
  if (effects.length === 0) {
    emptyBody('sens-sobol-body', 5, 'No Sobol sensitivity run yet.');
    if (!state.sobol.running) setStatus('sens-sobol-state', 'No Sobol sensitivity run yet.', null);
    return;
  }
  effects.forEach((e, i) => {
    const tr = document.createElement('tr');
    const vals = [
      String(i + 1),
      e.label + (e.unit ? ' (' + e.unit + ')' : ''),
      e.evidence_class || '-',
      fix(e.first_order, 3) + ' [' + fix(e.first_order_min, 3) + ', ' + fix(e.first_order_max, 3) + ']',
      fix(e.total_effect, 3) + ' [' + fix(e.total_min, 3) + ', ' + fix(e.total_max, 3) + ']',
    ];
    for (const v of vals) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = v;
      tr.appendChild(td);
    }
    body.appendChild(tr);
  });
  if (!state.sobol.running) {
    setStatus('sens-sobol-state', 'Sobol sensitivity complete: ' + (res.group || 'mechanics') + ', ' + (res.base_samples || 0) + ' base samples, ' + (res.runs || 0) + ' runs.', 'ok');
  }
}

function updateSobolProgress(p) {
  if (!p) return;
  const bar = $('sens-sobol-progress');
  const label = $('sens-sobol-progress-label');
  const total = Math.max(1, Number(p.total) || 1);
  const done = Math.max(0, Number(p.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

function closeSobolStream() {
  if (state.sobol.timer) {
    clearInterval(state.sobol.timer);
    state.sobol.timer = null;
  }
  if (state.sobol.es) {
    state.sobol.es.close();
    state.sobol.es = null;
  }
}

function applySobolResults(st) {
  if (!st || !st.sobol) return;
  state.sobol.result = st.sobol;
  renderSobol();
}

async function pollSobol(id) {
  try {
    const st = await getJSON('/api/demo/' + encodeURIComponent(id));
    if (state.sobol.id !== id) return;
    updateSobolProgress(st);
    if (st.status === 'running') return;
    closeSobolStream();
    if (state.sobol.applied === st.id) return;
    state.sobol.applied = st.id;
    state.sobol.running = false;
    hooks.setDemoBusy(false);
    applySobolResults(st);
    if (st.status === 'done') {
      setStatus('sens-sobol-state', 'Sobol sensitivity complete: ' + (st.total || st.done || 0) + ' runs.', 'ok');
    } else if (st.status === 'cancelled') {
      setStatus('sens-sobol-state', 'Sobol sensitivity cancelled.', null);
    } else {
      setStatus('sens-sobol-state', 'Sobol sensitivity error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('sens-sobol-state', 'Sobol sensitivity status unavailable: ' + e.message, 'error');
  }
}

function subscribeSobol(id) {
  closeSobolStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.sobol.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateSobolProgress(p);
      if (p.phase === 'start') setStatus('sens-sobol-state', 'Running ' + (p.current || 'Sobol sensitivity') + '...', null);
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.onerror = () => {
    /* polling covers completion */
  };
  state.sobol.timer = setInterval(() => pollSobol(id), 600);
  pollSobol(id);
}

export async function startSobolSensitivity(ev) {
  if (ev) ev.preventDefault();
  if (state.sobol.running || state.sens.running || state.sensGlobal.running || state.eda.running || state.demo.running) return;
  const samples = Math.min(64, Math.max(16, parseInt($('sens-sobol-samples').value, 10) || 32));
  const repeats = Math.min(4, Math.max(1, parseInt($('sens-sobol-repeats').value, 10) || 2));
  const duration = Math.min(600, Math.max(1, parseFloat($('sens-sobol-duration').value) || 120));
  const baseSeed = Math.max(1, parseInt($('sens-sobol-seed').value, 10) || 1);
  const group = $('sens-sobol-group') ? $('sens-sobol-group').value : 'mechanics';
  closeSobolStream();
  state.sobol.id = null;
  state.sobol.applied = null;
  state.sobol.result = null;
  renderSobol();
  try {
    hooks.setDemoBusy(true);
    state.sobol.running = true;
    const job = await postJSON('/api/sensitivity/sobol', { base_samples: samples, repeats: repeats, base_seed: baseSeed, duration_s: duration, group: group });
    state.sobol.id = job.id;
    subscribeSobol(job.id);
    setStatus('sens-sobol-state', 'Running Sobol sensitivity (' + group + '): ' + samples + ' base samples x ' + repeats + ' shifts...', null);
  } catch (e) {
    state.sobol.running = false;
    hooks.setDemoBusy(false);
    setStatus('sens-sobol-state', 'Sobol sensitivity failed to start: ' + e.message, 'error');
  }
}

export async function cancelSobolSensitivity() {
  if (!state.sobol.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.sobol.id) + '/cancel', {});
    setStatus('sens-sobol-state', 'Cancelling Sobol sensitivity...', null);
  } catch (e) {
    setStatus('sens-sobol-state', 'Cancel failed: ' + e.message, 'error');
  }
}

function jobProgress(prefix, p) {
  if (!p) return;
  const bar = $(prefix + '-progress');
  const label = $(prefix + '-progress-label');
  const total = Math.max(1, Number(p.total) || 1);
  const done = Math.max(0, Number(p.done) || 0);
  if (bar) {
    bar.max = 1;
    bar.value = p.status === 'done' ? 1 : Math.min(1, done / total);
  }
  if (label) {
    if (p.status === 'done') label.textContent = 'complete';
    else if (p.status === 'cancelled') label.textContent = 'cancelled';
    else if (p.status === 'error') label.textContent = 'error';
    else label.textContent = 'step ' + Math.min(total, done + 1) + ' of ' + total;
  }
}

function watchJob(target, id, prefix) {
  if (target.timer) clearInterval(target.timer);
  if (target.es) target.es.close();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  target.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      jobProgress(prefix, JSON.parse(ev.data));
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  const statusId = prefix + '-state';
  target.timer = setInterval(async () => {
    try {
      const st = await getJSON('/api/demo/' + encodeURIComponent(id));
      if (target.id !== id) return;
      jobProgress(prefix, st);
      if (st.status === 'running') return;
      if (target.timer) clearInterval(target.timer);
      if (target.es) target.es.close();
      target.timer = null;
      target.es = null;
      if (target.applied === st.id) return;
      target.applied = st.id;
      target.running = false;
      hooks.setDemoBusy(false);
      applyJobResult(target, st);
      if (prefix === 'conf' && st.status === 'done') return;
      if (st.status === 'done') setStatus(statusId, 'Complete: ' + (st.total || st.done || 0) + ' runs.', 'ok');
      else if (st.status === 'cancelled') setStatus(statusId, 'Cancelled.', null);
      else setStatus(statusId, 'Error: ' + (st.error || 'unknown'), 'error');
    } catch (e) {
      setStatus(statusId, 'Status unavailable: ' + e.message, 'error');
    }
  }, 700);
}

function applyJobResult(target, st) {
  if (st.pcr_grid) target.result = st.pcr_grid;
  if (st.horizon) target.result = st.horizon;
  if (st.glycolysis) {
    target.result = st.glycolysis;
    renderGlycolysis();
    if (!state.gly.runId) loadGlycolysis();
  }
  if (st.confirmation) {
    target.result = st.confirmation;
    renderConfirmation();
    if (!state.conf.runId) loadConfirmation();
  }
  if (st.scope_grid) {
    target.result = st.scope_grid;
    renderScope();
    if (!state.scope.runId) loadScope();
  }
  renderJobs();
}

function setJobLinks(prefix, runId) {
  const fileByPrefix = { pcr: 'pcr-grid', conf: 'confirmation', gly: 'glycolysis', scope: 'scope-grid' };
  const file = fileByPrefix[prefix] || prefix;
  const links = [
    [prefix + '-csv', runId ? '/api/runs/' + encodeURIComponent(runId) + '/' + file + '.csv' : null],
    [prefix + '-report', runId ? '/api/runs/' + encodeURIComponent(runId) + '/' + file + '.md' : null],
  ];
  for (const [id, href] of links) {
    const el = $(id);
    if (!el) continue;
    if (href) {
      el.href = href;
      el.hidden = false;
    } else {
      el.removeAttribute('href');
      el.hidden = true;
    }
  }
}

async function startPanelJob(ev, prefix, endpoint, stateObj, body, labelText) {
  if (ev) ev.preventDefault();
  if (stateObj.running || state.demo.running) return;
  if (stateObj.timer) clearInterval(stateObj.timer);
  if (stateObj.es) stateObj.es.close();
  stateObj.id = null;
  stateObj.applied = null;
  stateObj.result = null;
  setJobLinks(prefix, null);
  renderJobs();
  try {
    hooks.setDemoBusy(true);
    stateObj.running = true;
    const job = await postJSON(endpoint, body);
    stateObj.id = job.id;
    watchJob(stateObj, job.id, prefix);
    setStatus(prefix + '-state', labelText, null);
  } catch (e) {
    stateObj.running = false;
    hooks.setDemoBusy(false);
    setStatus(prefix + '-state', 'Failed to start: ' + e.message, 'error');
  }
}

export async function cancelPanelJob(prefix, stateObj) {
  if (!stateObj.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(stateObj.id) + '/cancel', {});
    setStatus(prefix + '-state', 'Cancelling...', null);
  } catch (e) {
    setStatus(prefix + '-state', 'Cancel failed: ' + e.message, 'error');
  }
}

export function renderJobs() {
  renderPCrGrid();
  renderHorizon();
  renderScope();
}

function gridScenarios(res) {
  const out = [];
  const seen = new Set();
  for (const c of res.cells || []) {
    if (!seen.has(c.scenario)) {
      seen.add(c.scenario);
      out.push({ key: c.scenario, label: c.scenario_label || c.scenario });
    }
  }
  return out;
}

function renderPCrGrid() {
  const body = $('pcr-body');
  const res = state.grid.result;
  const cells = res && Array.isArray(res.cells) ? res.cells : [];
  if (body) {
    body.textContent = '';
    if (cells.length === 0) emptyBody('pcr-body', 8, 'No PCr grid yet.');
    else for (const c of cells) {
      const st = c.stats || {};
      const n = Number(st.n) || 0;
      const tr = document.createElement('tr');
      const vals = [
        fix(c.capacity, 0),
        fix(c.shuttle_rate, 1),
        c.scenario_label || c.scenario,
        String(n),
        fix(st.distal_atp_mean, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n : '-',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      const verdict = document.createElement('td');
      verdict.textContent = c.verdict;
      verdict.className = c.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    }
  }
  const sel = $('pcr-scenario');
  if (sel && cells.length > 0) {
    const scenarios = gridScenarios(res);
    if (sel.options.length !== scenarios.length) {
      sel.textContent = '';
      for (const sc of scenarios) {
        const opt = document.createElement('option');
        opt.value = sc.key;
        opt.textContent = sc.label;
        sel.appendChild(opt);
      }
    }
    if (!scenarios.some((sc) => sc.key === state.grid.scenario)) state.grid.scenario = scenarios[0].key;
    sel.value = state.grid.scenario;
  }
  drawPCrHeatmap();
  if (!state.grid.running && cells.length === 0) setStatus('pcr-state', 'No PCr grid yet.', null);
}

export function drawPCrHeatmap() {
  const cv = $('pcr-heatmap');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 320;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.grid.result;
  const cells = (res && res.cells ? res.cells : []).filter((c) => c.scenario === state.grid.scenario);
  if (cells.length === 0) {
    ctx.fillStyle = pal.muted;
    ctx.font = '14px system-ui, sans-serif';
    ctx.fillText('No PCr grid yet.', 16, 28);
    cv.setAttribute('aria-label', 'PCr grid heatmap with no completed run.');
    return;
  }
  const caps = res.capacities || [];
  const rates = res.shuttle_rates || [];
  const left = 110;
  const top = 34;
  const cellW = Math.min(150, (cv.width - left - 120) / Math.max(1, rates.length));
  const cellH = 54;
  let max = 0.1;
  for (const c of cells) max = Math.max(max, Number(c.stats?.distal_atp_mean) || 0);
  ctx.fillStyle = pal.ink;
  ctx.font = '13px system-ui, sans-serif';
  ctx.textAlign = 'center';
  rates.forEach((r, j) => ctx.fillText(fix(r, 1) + '/s', left + cellW * j + cellW / 2, top - 12));
  ctx.textAlign = 'left';
  ctx.fillText('shuttle rate', left, 16);
  caps.forEach((cap, i) => {
    const y = top + i * cellH;
    ctx.fillStyle = pal.ink;
    ctx.textAlign = 'right';
    ctx.fillText(fix(cap, 0), left - 10, y + cellH / 2 + 4);
    ctx.textAlign = 'left';
    rates.forEach((r, j) => {
      const c = cells.find((x) => Number(x.capacity) === Number(cap) && Number(x.shuttle_rate) === Number(r));
      const x = left + j * cellW;
      const v = c ? Number(c.stats?.distal_atp_mean) || 0 : 0;
      const t = Math.max(0, Math.min(1, v / (max * 1.15)));
      const red = Math.round(30 + 200 * t);
      const green = Math.round(70 + 110 * t);
      const blue = Math.round(120 - 40 * t);
      ctx.fillStyle = 'rgb(' + red + ',' + green + ',' + blue + ')';
      ctx.fillRect(x + 1, y + 1, cellW - 2, cellH - 2);
      const lum = 0.299 * red + 0.587 * green + 0.114 * blue;
      ctx.fillStyle = lum > 135 ? '#0b0e11' : '#f8fafc';
      ctx.font = '12px ui-monospace, monospace';
      ctx.fillText(c ? fix(v, 2) : '-', x + 8, y + cellH / 2 + 4);
    });
  });
  ctx.fillStyle = pal.muted;
  ctx.font = '12px system-ui, sans-serif';
  ctx.fillText('rows: pool capacity (ATP per bin), columns: shuttle rate. Cell value: mean distal ATP. Brighter is higher.', left, cv.height - 10);
  cv.setAttribute('aria-label', 'Heatmap of mean distal ATP by pool capacity and shuttle rate for ' + (state.grid.scenario || 'the selected scenario') + '.');
}

function renderHorizon() {
  const body = $('horizon-body');
  const res = state.horizon.result;
  const cells = res && Array.isArray(res.cells) ? res.cells : [];
  if (!body) return;
  body.textContent = '';
  if (cells.length === 0) {
    emptyBody('horizon-body', 7, 'No horizon probe yet.');
    if (!state.horizon.running) setStatus('horizon-state', 'No horizon probe yet.', null);
    return;
  }
  for (const c of cells) {
    const st = c.stats || {};
    const n = Number(st.n) || 0;
    const tr = document.createElement('tr');
    const vals = [
      fix(c.axon_length_um, 0),
      c.buffer_label || c.buffer,
      String(n),
      fix(st.distal_atp_mean, 2),
      n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
      n > 0 ? (Number(st.survival_count) || 0) + '/' + n : '-',
    ];
    for (const v of vals) {
      const td = document.createElement('td');
      td.className = 'num';
      td.textContent = v;
      tr.appendChild(td);
    }
    const verdict = document.createElement('td');
    verdict.textContent = c.verdict;
    verdict.className = c.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
    tr.appendChild(verdict);
    body.appendChild(tr);
  }
}

async function loadGridAndHorizon() {
  for (const [kind, target, prefix] of [['pcr-grid', state.grid, 'pcr'], ['horizon', state.horizon, 'horizon']]) {
    try {
      const r = await fetch('/api/eda/' + kind + '/latest', { headers: { Accept: 'application/json' } });
      if (r.status === 204 || !r.ok) continue;
      const rec = await r.json();
      const payload = kind === 'pcr-grid' ? rec.pcr_grid : rec.horizon;
      if (!payload) continue;
      target.result = payload;
      target.runId = rec.id;
      target.applied = 'stored';
      setJobLinks(prefix, rec.id);
    } catch (e) {
      /* keep empty state */
    }
  }
  renderJobs();
}

function renderScope() {
  const res = state.scope.result;
  const cells = res && Array.isArray(res.cells) ? res.cells : [];
  const body = $('scope-body');
  if (body) {
    body.textContent = '';
    if (cells.length === 0) emptyBody('scope-body', 10, 'No scope grid yet.');
    else for (const c of cells) {
      const st = c.stats || {};
      const n = Number(st.n) || 0;
      const tr = document.createElement('tr');
      const vals = [
        fix(c.stmn2, 2),
        fix(c.axon_length_um, 0) + ' um',
        fix(c.dock_rate, 2),
        String(n),
        fix(st.distal_atp_mean, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n : '-',
        fix(st.jam_density_mean, 3),
        fix(st.stationary_fraction_mean, 3),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      const verdict = document.createElement('td');
      verdict.textContent = c.verdict;
      verdict.className = c.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    }
  }
  const effects = res && Array.isArray(res.effects) ? res.effects.filter((e) => e.family !== 'cell') : [];
  const ebody = $('scope-effect-body');
  if (ebody) {
    ebody.textContent = '';
    if (effects.length === 0) emptyBody('scope-effect-body', 7, 'No paired families yet.');
    else for (const e of effects) {
      const tr = document.createElement('tr');
      const vals = [
        e.family,
        e.label,
        String(Number(e.n) || 0),
        fix(e.mean_diff, 3),
        '[' + fix(e.ci95_low, 3) + ', ' + fix(e.ci95_high, 3) + ']',
        '[' + fix(e.ci95_low_adj, 3) + ', ' + fix(e.ci95_high_adj, 3) + ']',
        fix(e.p_adjusted, 4),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.textContent = v;
        tr.appendChild(td);
      }
      ebody.appendChild(tr);
    }
  }
  const hint = $('scope-cells-hint');
  if (hint) hint.textContent = cells.length ? cells.length + ' cells, ' + (res.runs || 0) + ' runs, ' + (res.seeds || 0) + ' seeds per cell.' : 'No results yet.';
  const dec = res && Array.isArray(res.decisions) ? res.decisions.find((d) => d.id === 'H5-core') : null;
  const decisionEl = $('scope-decision');
  if (decisionEl) {
    decisionEl.textContent = dec ? 'Decision: ' + dec.outcome + '. ' + dec.reason : 'No decision yet.';
  }
  drawScopeHeatmap();
  if (!state.scope.running && cells.length === 0) setStatus('scope-state', 'No scope grid yet. The pre-registered run uses seeds 801 to 864.', null);
}

export function drawScopeHeatmap() {
  const cv = $('scope-heatmap');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 340;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.scope.result;
  const cells = res && Array.isArray(res.effects) ? res.effects.filter((e) => e.family === 'cell') : [];
  if (cells.length === 0) {
    ctx.fillStyle = pal.muted;
    ctx.font = '14px system-ui, sans-serif';
    ctx.fillText('No scope grid yet.', 16, 28);
    cv.setAttribute('aria-label', 'Scope heatmap with no completed run.');
    return;
  }
  const stmn2 = [0.10, 0.35, 0.80];
  const lengths = [1000, 2000, 3000];
  const left = 120;
  const top = 38;
  const cellW = 150;
  const cellH = 64;
  let max = 1;
  for (const e of cells) max = Math.max(max, Math.abs(Number(e.mean_diff) || 0));
  ctx.fillStyle = pal.ink;
  ctx.font = '13px system-ui, sans-serif';
  ctx.textAlign = 'center';
  stmn2.forEach((s, j) => ctx.fillText(fix(s, 2), left + cellW * j + cellW / 2, top - 12));
  ctx.textAlign = 'left';
  ctx.fillText('STMN2', left, 16);
  lengths.forEach((len, i) => {
    const y = top + i * cellH;
    ctx.fillStyle = pal.ink;
    ctx.textAlign = 'right';
    ctx.fillText(fix(len, 0) + ' um', left - 10, y + cellH / 2 + 4);
    ctx.textAlign = 'left';
    stmn2.forEach((s, j) => {
      const e = cells.find((x) => Number(x.stmn2) === s && Number(x.axon_length_um) === len);
      const v = e ? Number(e.mean_diff) || 0 : 0;
      const t = Math.max(-1, Math.min(1, v / max));
      const red = Math.round(40 + 190 * Math.max(0, t));
      const green = Math.round(40 + 190 * Math.max(0, -t));
      ctx.fillStyle = 'rgb(' + red + ',' + green + ',70)';
      ctx.fillRect(left + cellW * j + 2, y + 2, cellW - 4, cellH - 4);
      const lum = 0.299 * red + 0.587 * green + 0.114 * 70;
      ctx.fillStyle = lum > 140 ? '#0b0e11' : '#f8fafc';
      ctx.font = '12px ui-monospace, monospace';
      ctx.fillText(e ? fix(v, 2) : '-', left + cellW * j + 12, y + cellH / 2 + 4);
    });
  });
  ctx.fillStyle = pal.muted;
  ctx.font = '12px system-ui, sans-serif';
  ctx.fillText('Cell value: docking off minus on mean distal ATP. Green is a rescue, red is a reversal.', left, cv.height - 12);
  cv.setAttribute('aria-label', 'Heatmap of docking-off minus on distal ATP by STMN2 and axon length.');
}

async function loadScope() {
  try {
    const r = await fetch('/api/eda/scope-grid/latest', { headers: { Accept: 'application/json' } });
    if (r.status === 204 || !r.ok) return;
    const rec = await r.json();
    if (!rec.scope_grid) return;
    state.scope.result = rec.scope_grid;
    state.scope.runId = rec.id;
    state.scope.applied = 'stored';
    setJobLinks('scope', rec.id);
    renderScope();
  } catch (e) {
    /* keep empty state */
  }
}

export function startScope(ev) {
  const stage = $('scope-stage').value || 'h5-core';
  const seeds = Math.min(128, Math.max(1, parseInt($('scope-seeds').value, 10) || 64));
  const duration = Math.min(600, Math.max(1, parseFloat($('scope-duration').value) || 120));
  const seed = Math.max(1, parseInt($('scope-seed').value, 10) || 801);
  return startPanelJob(ev, 'scope', '/api/eda/scope-grid', state.scope, { stage: stage, seeds: seeds, base_seed: seed, duration_s: duration }, 'Running ' + stage + ': 18 cells, ' + seeds + ' seeds per cell...');
}

export function startPCrGrid(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('pcr-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('pcr-duration').value) || 120));
  const seed = Math.max(1, parseInt($('pcr-seed').value, 10) || 1);
  return startPanelJob(ev, 'pcr', '/api/eda/pcr-grid', state.grid, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running PCr grid: 4 capacities by 4 shuttle rates by 3 scenarios...');
}

export function startHorizon(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('horizon-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('horizon-duration').value) || 120));
  const seed = Math.max(1, parseInt($('horizon-seed').value, 10) || 1);
  return startPanelJob(ev, 'horizon', '/api/eda/horizon', state.horizon, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running horizon probe: 3 axon lengths by 2 supply modes...');
}

export function renderConfirmation() {
  const res = state.conf.result;
  const decisions = res && Array.isArray(res.decisions) ? res.decisions : [];
  const effects = res && Array.isArray(res.effects) ? res.effects : [];
  const mde = res && Array.isArray(res.mde) ? res.mde : [];
  const dBody = $('conf-decision-body');
  if (dBody) {
    dBody.textContent = '';
    if (decisions.length === 0) emptyBody('conf-decision-body', 4, 'No confirmation run yet.');
    else decisions.forEach((d) => {
      const tr = document.createElement('tr');
      for (const v of [d.id, d.claim, d.outcome, d.reason]) {
        const td = document.createElement('td');
        td.textContent = v;
        tr.appendChild(td);
      }
      dBody.appendChild(tr);
    });
  }
  const logEl = $('conf-decision-log');
  if (logEl) logEl.textContent = res && res.decision_log ? res.decision_log : '';
  const eBody = $('conf-effect-body');
  if (eBody) {
    eBody.textContent = '';
    if (effects.length === 0) emptyBody('conf-effect-body', 10, 'No confirmation run yet.');
    else effects.forEach((e) => {
      const tr = document.createElement('tr');
      const vals = [
        e.family || '-',
        e.label,
        String(e.n || 0),
        (Number(e.mean_diff) >= 0 ? '+' : '') + fix(e.mean_diff, 3),
        Number(e.sd) < 1e-4 ? 'n/a' : fix(e.cohens_d, 3),
        '[' + fix(e.ci95_low, 3) + ', ' + fix(e.ci95_high, 3) + ']',
        Number(e.sd) < 1e-4 ? 'n/a' : '[' + fix(e.ci95_low_adj, 3) + ', ' + fix(e.ci95_high_adj, 3) + ']',
        Number(e.sd) < 1e-4 ? 'n/a' : '[' + fix(e.bootstrap_ci_low, 3) + ', ' + fix(e.bootstrap_ci_high, 3) + ']',
        Number(e.sd) < 1e-4 ? 'n/a' : fix(e.p_value, 4),
        Number(e.sd) < 1e-4 ? 'n/a' : fix(e.p_adjusted, 4),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      eBody.appendChild(tr);
    });
  }
  const mBody = $('conf-mde-body');
  if (mBody) {
    mBody.textContent = '';
    if (mde.length === 0) emptyBody('conf-mde-body', 4, 'No confirmation run yet.');
    else mde.forEach((m) => {
      const tr = document.createElement('tr');
      for (const v of [m.family, String(m.n || 0), fix(m.max_sd, 3), fix(m.mde, 3)]) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      mBody.appendChild(tr);
    });
  }
  if (!state.conf.running && decisions.length === 0) setStatus('conf-state', 'No confirmation run yet.', null);
  else if (!state.conf.running && decisions.length > 0) setStatus('conf-state', 'Confirmation complete: ' + decisions.map((d) => d.id + ' ' + d.outcome).join(', ') + '.', 'ok');
}

async function loadConfirmation() {
  try {
    const r = await fetch('/api/eda/confirmation/latest', { headers: { Accept: 'application/json' } });
    if (r.status !== 204 && r.ok) {
      const rec = await r.json();
      if (rec.confirmation) {
        state.conf.result = rec.confirmation;
        state.conf.runId = rec.id;
        setJobLinks('conf', rec.id);
      }
    }
  } catch (e) {
    /* keep empty state */
  }
  renderConfirmation();
}

export function startConfirmation(ev) {
  const seeds = Math.min(400, Math.max(1, parseInt($('conf-seeds').value, 10) || 310));
  const duration = Math.min(600, Math.max(1, parseFloat($('conf-duration').value) || 120));
  const seed = Math.max(101, parseInt($('conf-seed').value, 10) || 201);
  return startPanelJob(ev, 'conf', '/api/eda/confirmation', state.conf, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running held-out confirmation on seeds ' + seed + ' to ' + (seed + seeds - 1) + '...');
}

export function renderGlycolysis() {
  const res = state.gly.result;
  const cells = res && Array.isArray(res.cells) ? res.cells : [];
  const effects = res && Array.isArray(res.effects) ? res.effects : [];
  const body = $('gly-body');
  if (body) {
    body.textContent = '';
    if (cells.length === 0) emptyBody('gly-body', 8, 'No glycolysis run yet.');
    else cells.forEach((c) => {
      const st = c.stats || {};
      const n = Number(st.n) || 0;
      const tr = document.createElement('tr');
      const vals = [
        c.glycolysis ? 'on' : 'off',
        c.pcr ? 'on' : 'off',
        c.scenario_label || c.scenario,
        String(n),
        fix(st.distal_atp_mean, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n : '-',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      const verdict = document.createElement('td');
      verdict.textContent = c.verdict;
      verdict.className = c.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    });
  }
  const eBody = $('gly-effect-body');
  if (eBody) {
    eBody.textContent = '';
    if (effects.length === 0) emptyBody('gly-effect-body', 5, 'No glycolysis run yet.');
    else effects.forEach((e) => {
      const tr = document.createElement('tr');
      const vals = [
        e.label,
        String(e.n || 0),
        (Number(e.mean_diff) >= 0 ? '+' : '') + fix(e.mean_diff, 3),
        '[' + fix(e.ci95_low, 3) + ', ' + fix(e.ci95_high, 3) + ']',
        Number(e.sd) < 1e-4 ? 'n/a' : fix(e.p_value, 4),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      eBody.appendChild(tr);
    });
  }
  if (!state.gly.running && cells.length > 0) setStatus('gly-state', 'Glycolysis run complete: ' + (res.runs || 0) + ' runs. Exploratory, not confirmatory.', 'ok');
  else if (!state.gly.running) setStatus('gly-state', 'No glycolysis run yet.', null);
}

async function loadGlycolysis() {
  try {
    const r = await fetch('/api/eda/glycolysis/latest', { headers: { Accept: 'application/json' } });
    if (r.status !== 204 && r.ok) {
      const rec = await r.json();
      if (rec.glycolysis) {
        state.gly.result = rec.glycolysis;
        state.gly.runId = rec.id;
        setJobLinks('gly', rec.id);
      }
    }
  } catch (e) {
    /* keep empty state */
  }
  renderGlycolysis();
}

export function startGlycolysis(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('gly-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('gly-duration').value) || 120));
  const seed = Math.max(1, parseInt($('gly-seed').value, 10) || 1);
  return startPanelJob(ev, 'gly', '/api/eda/glycolysis', state.gly, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running glycolysis 2x2 in the parking desert...');
}

export async function resumeActiveDemo() {
  try {
    const r = await fetch('/api/demo/active', { headers: { Accept: 'application/json' } });
    if (r.status === 204 || !r.ok) return;
    const st = await r.json();
    if (!st || !st.id) return;
    if (st.label === 'glycolysis-2x2') {
      state.gly.id = st.id;
      state.gly.running = st.status === 'running';
      hooks.setDemoBusy(state.gly.running);
      jobProgress('gly', st);
      if (st.status === 'running') watchJob(state.gly, st.id, 'gly');
      else if (state.gly.applied !== st.id) {
        state.gly.applied = st.id;
        applyJobResult(state.gly, st);
      }
      return;
    }
    if (st.label === 'scope-grid') {
      state.scope.id = st.id;
      state.scope.running = st.status === 'running';
      hooks.setDemoBusy(state.scope.running);
      jobProgress('scope', st);
      if (st.status === 'running') watchJob(state.scope, st.id, 'scope');
      else if (state.scope.applied !== st.id) {
        state.scope.applied = st.id;
        applyJobResult(state.scope, st);
      }
      return;
    }
    if (st.label === 'confirmation') {
      state.conf.id = st.id;
      state.conf.running = st.status === 'running';
      hooks.setDemoBusy(state.conf.running);
      jobProgress('conf', st);
      if (st.status === 'running') watchJob(state.conf, st.id, 'conf');
      else if (state.conf.applied !== st.id) {
        state.conf.applied = st.id;
        applyJobResult(state.conf, st);
      }
      return;
    }
    if (st.label === 'pcr-grid' || st.label === 'horizon') {
      const target = st.label === 'pcr-grid' ? state.grid : state.horizon;
      target.id = st.id;
      target.running = st.status === 'running';
      hooks.setDemoBusy(target.running);
      jobProgress(st.label === 'pcr-grid' ? 'pcr' : 'horizon', st);
      if (st.status === 'running') {
        watchJob(target, st.id, st.label === 'pcr-grid' ? 'pcr' : 'horizon');
      } else if (target.applied !== st.id) {
        target.applied = st.id;
        applyJobResult(target, st);
      }
      return;
    }
    if (st.label === 'sensitivity-sobol') {
      state.sobol.id = st.id;
      state.sobol.running = st.status === 'running';
      hooks.setDemoBusy(state.sobol.running);
      updateSobolProgress(st);
      if (st.status === 'running') {
        subscribeSobol(st.id);
      } else if (state.sobol.applied !== st.id) {
        state.sobol.applied = st.id;
        applySobolResults(st);
      }
      return;
    }
    if (st.label === 'sensitivity-global') {
      state.sensGlobal.id = st.id;
      state.sensGlobal.running = st.status === 'running';
      hooks.setDemoBusy(state.sensGlobal.running);
      updateGlobalProgress(st);
      if (st.status === 'running') {
        subscribeGlobal(st.id);
      } else if (state.sensGlobal.applied !== st.id) {
        state.sensGlobal.applied = st.id;
        applyGlobalResults(st);
      }
      return;
    }
    if (st.label === 'sensitivity') {
      state.sens.id = st.id;
      state.sens.running = st.status === 'running';
      hooks.setDemoBusy(state.sens.running);
      updateSensProgress(st);
      if (st.status === 'running') {
        subscribeSens(st.id);
      } else if (state.sens.applied !== st.id) {
        state.sens.applied = st.id;
        applySensResults(st);
      }
      return;
    }
    if (st.label === 'ablation') {
      state.eda.id = st.id;
      state.eda.running = st.status === 'running';
      hooks.setDemoBusy(state.eda.running);
      updateEDAProgress(st);
      if (st.status === 'running') {
        subscribeEDA(st.id);
      } else if (state.eda.applied !== st.id) {
        state.eda.applied = st.id;
        applyEDAResults(st);
        refreshEDALinks();
      }
      return;
    }
    state.demo.id = st.id;
    state.demo.label = st.label || '';
    state.demo.mode = st.label || '';
    state.demo.running = st.status === 'running';
    hooks.setDemoBusy(state.demo.running);
    updateDemoProgressFromStatus(st);
    if (st.status === 'running') {
      subscribeDemo(st.id);
    } else if (state.demo.applied !== st.id) {
      state.demo.applied = st.id;
      applyDemoResults(st);
    }
  } catch (e) {
    /* no active demo */
  }
}

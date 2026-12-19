import {
  $,
  RUN_KIND_ABLATION,
  RUN_KIND_COMPARISON,
  RUN_KIND_SWEEP,
  fix,
  getJSON,
  hooks,
  postJSON,
  setStatus,
  setTableHead,
  setText,
  shortHash,
  state,
} from './state.js';

export async function loadRuns() {
  setStatus('runs-state', 'Loading runs', null);
  try {
    const data = await getJSON('/api/runs');
    state.runs.list = Array.isArray(data.runs) ? data.runs : [];
    renderRuns();
  } catch (e) {
    setStatus('runs-state', 'Runs unavailable: ' + e.message, 'error');
  }
}

export function renderRuns() {
  const body = $('runs-body');
  if (!body) return;
  body.textContent = '';
  if (state.runs.list.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 7;
    td.className = 'hint';
    td.textContent = 'No saved runs yet. Complete a sweep or a comparison.';
    tr.appendChild(td);
    body.appendChild(tr);
    setStatus('runs-state', 'No saved runs yet.', null);
    renderRunDetail();
    return;
  }
  setStatus('runs-state', state.runs.list.length + ' saved run' + (state.runs.list.length === 1 ? '' : 's') + '.', null);
  for (const run of state.runs.list) {
    const tr = document.createElement('tr');
    if (state.runs.selected && state.runs.selected.id === run.id) tr.classList.add('is-selected');
    const label = document.createElement('td');
    label.textContent = run.label || run.id;
    tr.appendChild(label);
    const kind = document.createElement('td');
    kind.textContent = run.kind;
    tr.appendChild(kind);
    const created = document.createElement('td');
    created.textContent = String(run.created || '').replace('T', ' ').slice(0, 19);
    tr.appendChild(created);
    const seed = document.createElement('td');
    seed.className = 'num';
    seed.textContent = String(run.seed);
    tr.appendChild(seed);
    const counts = document.createElement('td');
    counts.className = 'num';
    counts.textContent = 'n=' + (run.runs || 0) + ' / cells=' + (run.cells || 0);
    tr.appendChild(counts);
    const hash = document.createElement('td');
    hash.className = 'mono';
    hash.textContent = shortHash(run.content_hash);
    tr.appendChild(hash);
    const view = document.createElement('td');
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'btn';
    btn.textContent = 'View';
    btn.addEventListener('click', () => loadRunDetail(run.id));
    view.appendChild(btn);
    tr.appendChild(view);
    body.appendChild(tr);
  }
  renderCompareSelect();
}

async function loadRunDetail(id) {
  setStatus('run-detail-state', 'Loading run', null);
  try {
    const rec = await getJSON('/api/runs/' + encodeURIComponent(id));
    state.runs.selected = rec;
    renderRuns();
    renderRunDetail();
    setStatus('run-detail-state', 'Loaded ' + rec.id + '.', 'ok');
  } catch (e) {
    setStatus('run-detail-state', 'Run unavailable: ' + e.message, 'error');
  }
}

export function renderRunDetail() {
  const wrap = $('run-detail-wrap');
  if (!wrap) return;
  const rec = state.runs.selected;
  if (!rec) {
    wrap.hidden = true;
    return;
  }
  wrap.hidden = false;
  const threshold = Number(rec.threshold) || state.threshold;
  setText($('run-detail-title'), rec.label || rec.id);
  setText($('run-detail-meta'),
    rec.kind + ' - ' + String(rec.created || '').replace('T', ' ').slice(0, 19) +
    ' - seed ' + rec.seed + ' - threshold ' + fix(threshold, 2) + ' - ' + shortHash(rec.content_hash));
  const body = $('run-detail-body');
  body.textContent = '';
  const csv = $('btn-run-csv');
  if (csv) {
    csv.href = '/api/runs/' + encodeURIComponent(rec.id) + '/runs.csv';
    csv.hidden = false;
  }
  const bundle = $('btn-run-bundle');
  if (bundle) {
    bundle.href = '/api/runs/' + encodeURIComponent(rec.id) + '/bundle.zip';
    bundle.hidden = false;
  }
  setText($('run-detail-extra'), '');
  if (rec.kind === RUN_KIND_SWEEP && rec.sweep) {
    setTableHead('run-detail-head', ['STMN2', 'SNPH', 'n', 'Mean ATP', '95% CI', 'Survival', 'Stationary', 'Motor ATP', 'Attach', 'Stress', 'Size', 'Verdict']);
    const cells = (rec.sweep.cells || []).slice().sort((a, b) => (a.stmn2 - b.stmn2) || (a.snph - b.snph));
    for (const c of cells) {
      const st = c.stats || {};
      const n = Number(st.n) || Number(c.replicates) || 0;
      const tr = document.createElement('tr');
      const vals = [
        fix(c.stmn2, 2),
        fix(c.snph, 2),
        String(n),
        fix(c.distal_atp, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n + ' (' + fix((Number(st.survival_fraction) || 0) * 100, 0) + '%)' : '-',
        Number.isFinite(Number(c.stationary_fraction)) ? fix(c.stationary_fraction, 2) : 'n/a',
        fix(c.motor_atp, 2),
        fix((Number(c.attached_fraction) || 0) * 100, 0) + '%',
        fix(c.mean_stress, 4),
        fix(c.mean_size, 2),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      const ok = c.distal_atp >= threshold && c.nmj_health >= 0.5;
      const verdict = document.createElement('td');
      verdict.textContent = ok ? 'Survives' : 'Collapse';
      verdict.className = ok ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    }
    const boundary = rec.sweep.boundary || [];
    const extra = boundary.length === 0
      ? 'No boundary data.'
      : 'Boundary: ' + boundary.map((p) => 'SNPH ' + fix(p.snph, 2) + ' -> STMN2 ' + (p.found ? fix(p.stmn2, 2) : 'not crossed') + ' (' + (p.found ? p.method : 'grid-limited') + ')').join('; ');
    setText($('run-detail-extra'), extra);
  } else if (rec.kind === RUN_KIND_COMPARISON && rec.comparison) {
    setTableHead('run-detail-head', ['Scenario', 'n', 'Mean ATP', '95% CI', 'Survival', 'Stationary', 'Motor ATP', 'Attach', 'Stress', 'Size', 'Verdict']);
    for (const s of rec.comparison.summaries || []) {
      const st = s.stats || {};
      const tr = document.createElement('tr');
      const vals = [
        s.label,
        String(st.n || 0),
        fix(st.distal_atp_mean, 2),
        Number(st.n) > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        (Number(st.survival_count) || 0) + '/' + (st.n || 0),
        rec.legacy ? 'n/a' : fix(st.stationary_fraction_mean, 2),
        fix(st.motor_atp_mean, 2),
        fix((Number(st.attached_fraction_mean) || 0) * 100, 0) + '%',
        fix(st.mean_stress_mean, 4),
        fix(st.mean_size_mean, 2),
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.textContent = v;
        tr.appendChild(td);
      }
      const verdict = document.createElement('td');
      verdict.textContent = s.verdict;
      verdict.className = s.verdict === 'Survives' ? 'verdict-ok' : 'verdict-bad';
      tr.appendChild(verdict);
      body.appendChild(tr);
    }
    const paired = rec.comparison.paired || [];
    const extra = paired.length === 0
      ? 'No paired effects.'
      : 'Paired: ' + paired.map((p) => p.label + ' ' + (p.mean_diff >= 0 ? '+' : '') + fix(p.mean_diff, 2) + ' ATP [' + fix(p.ci95_low, 2) + ', ' + fix(p.ci95_high, 2) + '], ' + fix((Number(p.positive_fraction) || 0) * 100, 0) + '% positive').join('; ');
    setText($('run-detail-extra'), extra);
  } else if (rec.kind === RUN_KIND_ABLATION && rec.eda) {
    setTableHead('run-detail-head', ['Configuration', 'Scenario', 'n', 'Mean ATP', '95% CI', 'Survival', 'ATP p50', 'Time p50', 'Verdict']);
    for (const g of rec.eda.groups || []) {
      const st = g.stats || {};
      const q = g.distal_atp_quantiles || {};
      const ttt = g.time_to_threshold_quantiles || {};
      const n = Number(st.n) || 0;
      const tr = document.createElement('tr');
      const vals = [
        g.config_label || g.config,
        g.scenario_label || g.scenario,
        String(n),
        fix(st.distal_atp_mean, 2),
        n > 1 ? '[' + fix(st.distal_atp_ci95_low, 2) + ', ' + fix(st.distal_atp_ci95_high, 2) + ']' : '-',
        n > 0 ? (Number(st.survival_count) || 0) + '/' + n : '-',
        fix(q.p50, 2),
        fix(ttt.p50, 1),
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
      body.appendChild(tr);
    }
    const deltas = rec.eda.deltas || [];
    setText($('run-detail-extra'), deltas.length === 0 ? 'No configuration deltas.' : 'Deltas: ' + deltas.map((d) => (d.config_label || d.config) + ' ' + (Number(d.mean_diff) >= 0 ? '+' : '') + fix(d.mean_diff, 2) + ' ATP').join('; '));
  } else {
    setStatus('run-detail-state', 'This run has no supported summary.', 'error');
    setTableHead('run-detail-head', []);
  }
  renderCompareSelect();
}

export function renderCompareSelect() {
  const sel = $('run-compare-select');
  const btn = $('btn-run-compare');
  if (!sel) return;
  sel.textContent = '';
  const selected = state.runs.selected;
  const options = state.runs.list.filter((r) => (!selected || r.id !== selected.id) && (!selected || r.kind === selected.kind));
  if (!selected || options.length === 0) {
    const opt = document.createElement('option');
    opt.value = '';
    opt.textContent = selected ? 'No other ' + selected.kind + ' run' : 'Select a run first';
    sel.appendChild(opt);
    sel.disabled = true;
    if (btn) btn.disabled = true;
    return;
  }
  sel.disabled = false;
  if (btn) btn.disabled = false;
  const first = document.createElement('option');
  first.value = '';
  first.textContent = 'Choose a run';
  sel.appendChild(first);
  for (const r of options) {
    const opt = document.createElement('option');
    opt.value = r.id;
    opt.textContent = (r.label || r.id) + ' (' + r.kind + ')';
    sel.appendChild(opt);
  }
}

export function useRunInValidation(rec) {
  if (!rec) return;
  state.threshold = Number(rec.threshold) || state.threshold;
  if (rec.kind === RUN_KIND_SWEEP && rec.sweep) {
    state.sweep.result = {
      config: rec.sweep.config,
      cells: rec.sweep.cells,
      boundary: rec.sweep.boundary,
      threshold: rec.threshold,
      nmj_health_threshold: rec.nmj_health_threshold,
    };
    state.sweep.wallMs = null;
    hooks.updateThresholdLabels();
    hooks.renderHeatmap(state.sweep.result);
    hooks.renderRepro();
    hooks.selectTab('params');
  } else if (rec.kind === RUN_KIND_COMPARISON && rec.comparison) {
    state.compareRows = (rec.comparison.summaries || []).map((s) => ({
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
      nmj_health: s.stats.nmj_health_mean,
      dying_back: s.stats.dying_back_mean,
      mean_track_integrity: s.stats.track_integrity_mean,
      jam_density: s.stats.jam_density_mean,
      stationary_fraction: rec.legacy ? NaN : s.stats.stationary_fraction_mean,
      verdict: s.verdict,
    }));
    state.pairedEffects = rec.comparison.paired || [];
    hooks.updateThresholdLabels();
    hooks.renderCompareTable();
    hooks.renderPairedEffects();
    hooks.updateTakeaway();
    hooks.renderRepro();
    hooks.selectTab('params');
  } else if (rec.kind === RUN_KIND_ABLATION && rec.eda) {
    state.eda.result = rec.eda;
    state.eda.loaded = true;
    hooks.setEDALinks(rec.id);
    hooks.renderEDA();
    hooks.selectTab('experiments');
    hooks.applyExploreGroup('ablation');
    setStatus('run-detail-state', 'Loaded ' + rec.id + ' into Experiments.', 'ok');
    return;
  } else {
    setStatus('run-detail-state', 'This run has no summary to load.', 'error');
    return;
  }
  setStatus('run-detail-state', 'Loaded ' + rec.id + ' into Validation.', 'ok');
}

export async function replayRun(rec) {
  if (!rec) return;
  if (rec.kind === RUN_KIND_SWEEP) {
    setStatus('sweep-state', 'Starting sweep replay...', null);
  } else if (rec.kind === RUN_KIND_ABLATION) {
    setStatus('eda-state', 'Starting ablation replay...', null);
  } else {
    setStatus('demo-state', 'Starting comparison replay...', null);
  }
  try {
    const res = await postJSON('/api/runs/' + encodeURIComponent(rec.id) + '/replay', {});
    if (res.kind === RUN_KIND_SWEEP) {
      state.sweep.id = res.id;
      state.sweep.startedAt = null;
      state.sweep.result = null;
      state.sweep.wallMs = null;
      const link = $('csv-link');
      if (link) link.hidden = true;
      const runs = $('runs-csv-link');
      if (runs) runs.hidden = true;
      hooks.renderHeatData([]);
      hooks.renderBoundaryBody('boundary-body', []);
      hooks.setSweepBusy(true);
      hooks.subscribeSweep(res.id);
      hooks.selectTab('experiments');
      hooks.applyExploreGroup('sweep');
      setStatus('sweep-state', 'Replaying saved sweep...', null);
    } else if (res.kind === RUN_KIND_ABLATION) {
      hooks.closeEDAStream();
      state.eda.id = res.id;
      state.eda.running = true;
      state.eda.applied = null;
      state.eda.result = null;
      state.eda.loaded = true;
      hooks.setEDALinks(null);
      hooks.renderEDA();
      hooks.setDemoBusy(true);
      hooks.subscribeEDA(res.id);
      hooks.selectTab('experiments');
      hooks.applyExploreGroup('ablation');
      setStatus('eda-state', 'Replaying saved ablation...', null);
    } else {
      hooks.clearCompare();
      state.demo.id = res.id;
      state.demo.mode = 'comparison';
      state.demo.running = true;
      state.demo.applied = null;
      hooks.setDemoBusy(true);
      hooks.subscribeDemo(res.id);
      hooks.selectTab('live');
      setStatus('demo-state', 'Replaying saved comparison...', null);
    }
    setStatus('run-detail-state', 'Replay started: ' + res.id + '.', 'ok');
  } catch (e) {
    setStatus('run-detail-state', 'Replay failed: ' + e.message, 'error');
  }
}

export async function deleteRun(rec) {
  if (!rec) return;
  if (!window.confirm('Delete saved run ' + rec.id + '?')) return;
  try {
    const r = await fetch('/api/runs/' + encodeURIComponent(rec.id), { method: 'DELETE' });
    if (!r.ok) {
      let msg = r.status + ' ' + r.statusText;
      try {
        const j = await r.json();
        if (j && j.error) msg = j.error;
      } catch (e) {
        /* keep the status text */
      }
      throw new Error(msg);
    }
    state.runs.selected = null;
    renderRunDetail();
    await loadRuns();
    setStatus('runs-state', 'Deleted ' + rec.id + '.', 'ok');
  } catch (e) {
    setStatus('run-detail-state', 'Delete failed: ' + e.message, 'error');
  }
}

export async function compareRuns() {
  const a = state.runs.selected;
  const sel = $('run-compare-select');
  const bId = sel ? sel.value : '';
  if (!a || !bId) {
    setStatus('run-compare-state', 'Select a run and a matching run to compare.', 'error');
    return;
  }
  try {
    const b = await getJSON('/api/runs/' + encodeURIComponent(bId));
    if (a.kind !== b.kind) {
      setStatus('run-compare-state', 'Choose two runs of the same kind.', 'error');
      return;
    }
    renderRunCompare(a, b);
  } catch (e) {
    setStatus('run-compare-state', 'Compare failed: ' + e.message, 'error');
  }
}

function renderRunCompare(a, b) {
  const body = $('run-compare-body');
  if (!body) return;
  body.textContent = '';
  setStatus('run-compare-state', 'Comparing ' + (a.label || a.id) + ' and ' + (b.label || b.id) + '.', 'ok');
  if (a.kind === RUN_KIND_COMPARISON && a.comparison && b.comparison) {
    setTableHead('run-compare-head', ['Scenario', 'A mean (n)', 'B mean (n)', 'Delta (B - A)', 'A survival', 'B survival']);
    const mapA = new Map((a.comparison.summaries || []).map((s) => [s.label, s]));
    const mapB = new Map((b.comparison.summaries || []).map((s) => [s.label, s]));
    const labels = [...new Set([...mapA.keys(), ...mapB.keys()])];
    for (const label of labels) {
      const sa = mapA.get(label);
      const sb = mapB.get(label);
      const tr = document.createElement('tr');
      const vals = [
        label,
        sa ? fix(sa.stats.distal_atp_mean, 2) + ' (' + sa.stats.n + ')' : '-',
        sb ? fix(sb.stats.distal_atp_mean, 2) + ' (' + sb.stats.n + ')' : '-',
        sa && sb ? (sb.stats.distal_atp_mean - sa.stats.distal_atp_mean >= 0 ? '+' : '') + fix(sb.stats.distal_atp_mean - sa.stats.distal_atp_mean, 2) : '-',
        sa ? (Number(sa.stats.survival_count) || 0) + '/' + sa.stats.n : '-',
        sb ? (Number(sb.stats.survival_count) || 0) + '/' + sb.stats.n : '-',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      body.appendChild(tr);
    }
    return;
  }
  if (a.kind === RUN_KIND_SWEEP && a.sweep && b.sweep) {
    setTableHead('run-compare-head', ['STMN2', 'SNPH', 'A mean', 'B mean', 'Delta (B - A)', 'A survival', 'B survival']);
    const key = (c) => fix(c.stmn2, 4) + '|' + fix(c.snph, 4);
    const mapA = new Map((a.sweep.cells || []).map((c) => [key(c), c]));
    const mapB = new Map((b.sweep.cells || []).map((c) => [key(c), c]));
    const keys = [...new Set([...mapA.keys(), ...mapB.keys()])].sort((x, y) => {
      const [ax, ay] = x.split('|').map(Number);
      const [bx, by] = y.split('|').map(Number);
      return (ax - bx) || (ay - by);
    });
    for (const k of keys) {
      const ca = mapA.get(k);
      const cb = mapB.get(k);
      const [stmn2, snph] = k.split('|');
      const tr = document.createElement('tr');
      const vals = [
        stmn2,
        snph,
        ca ? fix(ca.distal_atp, 2) : '-',
        cb ? fix(cb.distal_atp, 2) : '-',
        ca && cb ? (cb.distal_atp - ca.distal_atp >= 0 ? '+' : '') + fix(cb.distal_atp - ca.distal_atp, 2) : '-',
        ca ? (Number((ca.stats || {}).survival_count) || 0) + '/' + ((ca.stats || {}).n || 0) : '-',
        cb ? (Number((cb.stats || {}).survival_count) || 0) + '/' + ((cb.stats || {}).n || 0) : '-',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      body.appendChild(tr);
    }
    return;
  }
  if (a.kind === RUN_KIND_ABLATION && a.eda && b.eda) {
    setTableHead('run-compare-head', ['Configuration', 'Scenario', 'A mean (n)', 'B mean (n)', 'Delta (B - A)', 'A survival', 'B survival']);
    const key = (g) => (g.config || '') + '|' + (g.scenario || '');
    const mapA = new Map((a.eda.groups || []).map((g) => [key(g), g]));
    const mapB = new Map((b.eda.groups || []).map((g) => [key(g), g]));
    const keys = [...new Set([...mapA.keys(), ...mapB.keys()])];
    for (const k of keys) {
      const ga = mapA.get(k);
      const gb = mapB.get(k);
      const g = ga || gb;
      const tr = document.createElement('tr');
      const vals = [
        g.config_label || g.config,
        g.scenario_label || g.scenario,
        ga ? fix(ga.stats.distal_atp_mean, 2) + ' (' + ga.stats.n + ')' : '-',
        gb ? fix(gb.stats.distal_atp_mean, 2) + ' (' + gb.stats.n + ')' : '-',
        ga && gb ? (gb.stats.distal_atp_mean - ga.stats.distal_atp_mean >= 0 ? '+' : '') + fix(gb.stats.distal_atp_mean - ga.stats.distal_atp_mean, 2) : '-',
        ga ? (Number(ga.stats.survival_count) || 0) + '/' + ga.stats.n : '-',
        gb ? (Number(gb.stats.survival_count) || 0) + '/' + gb.stats.n : '-',
      ];
      for (const v of vals) {
        const td = document.createElement('td');
        td.className = 'num';
        td.textContent = v;
        tr.appendChild(td);
      }
      body.appendChild(tr);
    }
    return;
  }
  setStatus('run-compare-state', 'Choose two runs with the same summary shape.', 'error');
  setTableHead('run-compare-head', []);
}

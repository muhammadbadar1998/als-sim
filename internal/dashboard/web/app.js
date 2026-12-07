'use strict';

const $ = (id) => document.getElementById(id);

const state = {
  tab: 'live',
  status: null,
  telemetry: null,
  geometry: { lanes: 8, bins: 400 },
  kymo: [],
  maxKymo: 600,
  follow: true,
  scrub: 0,
  series: { atp: [], integrity: [], jam: [] },
  specs: [],
  values: {},
  presets: [],
  threshold: 1.5,
  demoBusy: false,
  es: null,
  sweep: { id: null, es: null, timer: null },
  work: null,
  activeDoc: 'PLAN',
};

function fix(v, d) {
  const n = Number(v);
  return Number.isFinite(n) ? n.toFixed(d) : (0).toFixed(d);
}

function setText(el, text) {
  if (el) el.textContent = text;
}

function setStatus(id, text, kind) {
  const el = $(id);
  if (!el) return;
  el.textContent = text;
  el.classList.remove('is-error', 'is-ok');
  if (kind) el.classList.add('is-' + kind);
}

async function getJSON(url) {
  const r = await fetch(url, { headers: { Accept: 'application/json' } });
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
  return r.json();
}

async function postJSON(url, body) {
  const r = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(body),
  });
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
  return r.json();
}

function initTabs() {
  document.querySelectorAll('.tab').forEach((btn) => {
    btn.addEventListener('click', () => selectTab(btn.dataset.tab));
  });
}

function selectTab(name) {
  state.tab = name;
  document.querySelectorAll('.tab').forEach((b) => {
    const on = b.dataset.tab === name;
    b.setAttribute('aria-selected', on ? 'true' : 'false');
    b.classList.toggle('is-active', on);
  });
  document.querySelectorAll('.tabpanel').forEach((p) => {
    p.classList.toggle('hidden', p.id !== 'tab-' + name);
  });
  if (name === 'config') loadConfig();
  if (name === 'engineering' && !state.work) loadWork();
}

function setConn(text, ok) {
  const el = $('conn');
  if (!el) return;
  el.textContent = text;
  el.classList.toggle('is-ok', !!ok);
  el.classList.toggle('is-error', !ok);
}

function applyStatus(s) {
  if (!s) return;
  state.status = s;
  if (s.geometry) state.geometry = s.geometry;
  setText($('clock'), 't ' + fix(s.time, 2) + ' s - step ' + s.step);
  const play = $('btn-play');
  if (play) play.textContent = s.playing ? 'Pause' : 'Play';
  const seed = $('seed');
  if (seed && document.activeElement !== seed) seed.value = String(s.seed);
  const speed = $('speed');
  if (speed && document.activeElement !== speed) speed.value = String(s.speed);
  setText($('speed-label'), fix(s.speed, 1) + 'x');
}

function pushSeries(key, value) {
  const arr = state.series[key];
  arr.push(Number(value) || 0);
  if (arr.length > 1200) arr.shift();
}

function applyTelemetry(t) {
  if (!t) return;
  state.telemetry = t;
  setText($('stat-atp'), fix(t.distal_atp, 3));
  setText($('stat-nmj'), fix(t.nmj_health, 3));
  setText($('stat-db'), fix(t.dying_back, 3));
  setText($('stat-int'), fix(t.mean_track_integrity, 3));
  setText($('stat-jam'), fix(t.jam_density, 3));
  setText($('stat-mh'), fix(t.mean_mito_health, 3));
  setText($('stat-count'), String(t.mito_count || 0));
  setSurvival(t);
  pushSeries('atp', t.distal_atp);
  pushSeries('integrity', t.mean_track_integrity);
  pushSeries('jam', t.jam_density);
}

function setSurvival(t) {
  const card = $('survival');
  const text = $('survival-text');
  const label = $('survival-label');
  if (!card || !text) return;
  const atp = Number(t.distal_atp) || 0;
  const ok = atp >= state.threshold;
  text.textContent = (ok ? 'Survives ' : 'Starving ') + fix(atp, 2);
  card.classList.toggle('is-ok', ok);
  card.classList.toggle('is-error', !ok);
  if (label) label.textContent = 'NMJ status, threshold ' + fix(state.threshold, 2);
}

function currentFrame() {
  if (state.kymo.length === 0) return null;
  const idx = Math.min(Math.max(0, state.scrub), state.kymo.length - 1);
  return state.kymo[idx];
}

function addFrame(f) {
  state.kymo.push(f);
  if (state.kymo.length > state.maxKymo) state.kymo.shift();
  if (state.follow) {
    state.scrub = state.kymo.length - 1;
    renderAxon(f);
  }
  renderKymo();
  updateScrubber();
}

function renderAxon(frame) {
  const cv = $('axon');
  if (!cv || !frame) return;
  const g = state.geometry || {};
  const lanes = Math.max(1, g.lanes || 1);
  const bins = Math.max(1, g.bins || 1);
  cv.width = 1000;
  cv.height = Math.max(80, lanes * 18 + 2);
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const cw = cv.width / bins;
  const ch = cv.height / lanes;
  const tracks = frame.tracks || [];
  const codes = frame.codes || [];
  for (let lane = 0; lane < lanes; lane++) {
    for (let bin = 0; bin < bins; bin++) {
      const idx = lane * bins + bin;
      const shade = Math.round(18 + ((tracks[idx] || 0) / 255) * 120);
      ctx.fillStyle = 'rgb(' + shade + ',' + (shade + 4) + ',' + (shade + 8) + ')';
      ctx.fillRect(bin * cw, lane * ch, Math.ceil(cw), Math.ceil(ch));
      const code = codes[idx] || 0;
      if (code) {
        ctx.fillStyle = code === 2 ? '#d9a441' : code === 3 ? '#df6b55' : '#46c99a';
        ctx.fillRect(bin * cw, lane * ch + ch * 0.2, Math.max(1.5, cw), Math.max(1, ch * 0.6));
      }
    }
  }
}

function renderKymo() {
  const cv = $('kymo');
  if (!cv) return;
  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const lanes = Math.max(1, g.lanes || 1);
  cv.width = 1000;
  cv.height = 360;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const frames = state.kymo;
  const n = frames.length;
  if (n === 0) return;
  const rows = Math.min(n, 360);
  const start = n - rows;
  const cw = cv.width / bins;
  const rh = cv.height / rows;
  for (let r = 0; r < rows; r++) {
    const f = frames[start + r];
    const codes = f.codes || [];
    const y = r * rh;
    for (let bin = 0; bin < bins; bin++) {
      let code = 0;
      for (let lane = 0; lane < lanes; lane++) {
        const c = codes[lane * bins + bin] || 0;
        if (c > code) code = c;
      }
      if (code) {
        ctx.fillStyle = code === 2 ? '#d9a441' : code === 3 ? '#df6b55' : '#46c99a';
        ctx.fillRect(bin * cw, y, Math.max(1, cw), Math.ceil(rh));
      }
    }
  }
}

function drawSeries(id, series, color) {
  const cv = $(id);
  if (!cv) return;
  cv.width = 360;
  cv.height = 110;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  ctx.strokeStyle = '#20272e';
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(0, cv.height - 1);
  ctx.lineTo(cv.width, cv.height - 1);
  ctx.stroke();
  if (series.length < 2) {
    ctx.fillStyle = '#a7b3bf';
    ctx.font = '12px system-ui, sans-serif';
    ctx.fillText('waiting for samples', 10, 22);
    return;
  }
  let max = 0;
  for (let i = 0; i < series.length; i++) if (series[i] > max) max = series[i];
  const top = max > 0 ? max : 1;
  ctx.strokeStyle = color;
  ctx.lineWidth = 2;
  ctx.beginPath();
  for (let i = 0; i < series.length; i++) {
    const x = (i / (series.length - 1)) * (cv.width - 4) + 2;
    const y = cv.height - 4 - Math.min(1, series[i] / top) * (cv.height - 12);
    if (i === 0) ctx.moveTo(x, y);
    else ctx.lineTo(x, y);
  }
  ctx.stroke();
}

function renderCharts() {
  drawSeries('chart-atp', state.series.atp, '#46c99a');
  drawSeries('chart-int', state.series.integrity, '#7fb2e5');
  drawSeries('chart-jam', state.series.jam, '#d9a441');
}

function applyHistory(samples) {
  if (!Array.isArray(samples)) return;
  state.series = { atp: [], integrity: [], jam: [] };
  for (const t of samples) {
    state.series.atp.push(Number(t.distal_atp) || 0);
    state.series.integrity.push(Number(t.mean_track_integrity) || 0);
    state.series.jam.push(Number(t.jam_density) || 0);
  }
  renderCharts();
}

async function refreshHistory() {
  try {
    const hist = await getJSON('/api/history?limit=1200');
    if (hist && Array.isArray(hist.samples)) applyHistory(hist.samples);
  } catch (e) {
    /* keep the current chart series */
  }
}

function updateScrubber() {
  const r = $('scrub');
  if (!r) return;
  r.disabled = state.kymo.length < 2;
  r.max = String(Math.max(0, state.kymo.length - 1));
  if (state.follow) {
    state.scrub = state.kymo.length - 1;
  } else if (state.scrub >= state.kymo.length) {
    state.scrub = state.kymo.length - 1;
  }
  r.value = String(Math.max(0, state.scrub));
  const f = currentFrame();
  setText($('scrub-label'), f ? 'frame t ' + fix(f.time, 2) + ' s' : 'no frames');
}

function renderAll() {
  const f = currentFrame();
  if (f) renderAxon(f);
  renderKymo();
  renderCharts();
  updateScrubber();
}

async function loadInitial() {
  try {
    const res = await Promise.all([
      getJSON('/api/state'),
      getJSON('/api/kymograph?limit=600'),
      getJSON('/api/params').catch(() => null),
      getJSON('/api/history?limit=1200').catch(() => null),
    ]);
    const st = res[0];
    const ky = res[1];
    const params = res[2];
    const hist = res[3];
    if (params && params.values && Number.isFinite(Number(params.values.nmj_survival_threshold))) {
      state.threshold = Number(params.values.nmj_survival_threshold);
    }
    applyStatus(st.status);
    applyTelemetry(st.telemetry);
    if (ky && Array.isArray(ky.frames)) state.kymo = ky.frames;
    if (hist && Array.isArray(hist.samples)) applyHistory(hist.samples);
    setStatus('live-state', '', null);
    renderAll();
  } catch (e) {
    setStatus('live-state', 'Live data unavailable: ' + e.message, 'error');
  }
}

function connectStream() {
  const es = new EventSource('/api/stream');
  state.es = es;
  es.onopen = () => setConn('Live', true);
  es.onerror = () => setConn('Reconnecting', false);
  es.addEventListener('hello', () => setConn('Live', true));
  es.addEventListener('status', (ev) => {
    try {
      applyStatus(JSON.parse(ev.data));
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.addEventListener('telemetry', (ev) => {
    try {
      applyTelemetry(JSON.parse(ev.data));
      renderCharts();
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.addEventListener('kymo', (ev) => {
    try {
      addFrame(JSON.parse(ev.data));
    } catch (e) {
      /* ignore malformed frame */
    }
  });
}

async function control(action, extra) {
  try {
    const body = Object.assign({ action: action }, extra || {});
    const st = await postJSON('/api/control', body);
    applyStatus(st.status);
    setStatus('live-state', '', null);
  } catch (e) {
    setStatus('live-state', 'Control failed: ' + e.message, 'error');
  }
}

function initControls() {
  $('btn-play').addEventListener('click', () => {
    const playing = state.status && state.status.playing;
    control(playing ? 'pause' : 'play');
  });
  $('btn-step').addEventListener('click', () => control('step', { seconds: 0.1 }));
  $('btn-reset').addEventListener('click', () => control('reset'));
  $('btn-seed').addEventListener('click', () => {
    const v = parseInt($('seed').value, 10);
    if (!Number.isFinite(v)) return;
    control('seed', { seed: v });
  });
  $('speed').addEventListener('input', () => {
    setText($('speed-label'), fix(parseFloat($('speed').value), 1) + 'x');
  });
  $('speed').addEventListener('change', () => {
    control('speed', { speed: parseFloat($('speed').value) });
  });
  $('scrub').addEventListener('input', () => {
    const idx = parseInt($('scrub').value, 10) || 0;
    state.scrub = idx;
    state.follow = idx >= state.kymo.length - 1;
    const f = currentFrame();
    if (f) renderAxon(f);
    updateScrubber();
  });
}

function isRestart(spec) {
  return spec.apply === 1 || spec.apply === 'restart';
}

async function loadParams() {
  setStatus('params-state', 'Loading parameters', null);
  try {
    const data = await getJSON('/api/params');
    state.specs = data.specs || [];
    state.values = data.values || {};
    if (state.values.nmj_survival_threshold != null) {
      state.threshold = Number(state.values.nmj_survival_threshold);
    }
    buildParams();
    setStatus('params-state', '', null);
  } catch (e) {
    setStatus('params-state', 'Parameters unavailable: ' + e.message, 'error');
  }
}

function loadConfig() {
  if (state.specs.length === 0) loadParams();
  if (state.presets.length === 0) loadPresets();
}

async function loadPresets() {
  try {
    const data = await getJSON('/api/presets');
    state.presets = data.presets || [];
    buildPresetSelect();
  } catch (e) {
    setStatus('params-state', 'Presets unavailable: ' + e.message, 'error');
  }
}

function buildPresetSelect() {
  const sel = $('preset-select');
  if (!sel) return;
  sel.textContent = '';
  if (state.presets.length === 0) {
    const opt = document.createElement('option');
    opt.value = '';
    opt.textContent = 'No presets available';
    sel.appendChild(opt);
    sel.disabled = true;
    updatePresetDesc();
    return;
  }
  sel.disabled = false;
  state.presets.forEach((preset) => {
    const opt = document.createElement('option');
    opt.value = preset.name;
    opt.textContent = preset.label;
    sel.appendChild(opt);
  });
  updatePresetDesc();
}

function updatePresetDesc() {
  const sel = $('preset-select');
  const desc = $('preset-desc');
  if (!sel || !desc) return;
  const preset = state.presets.find((p) => p.name === sel.value);
  desc.textContent = preset ? preset.description : '';
}

async function applyPreset() {
  const sel = $('preset-select');
  if (!sel || !sel.value) return;
  try {
    const res = await postJSON('/api/presets/' + encodeURIComponent(sel.value), {});
    if (res.values) state.values = res.values;
    if (state.values.nmj_survival_threshold != null) {
      state.threshold = Number(state.values.nmj_survival_threshold);
    }
    if (res.status) applyStatus(res.status);
    buildParams();
    const preset = state.presets.find((p) => p.name === sel.value);
    setStatus('params-state', 'Preset applied: ' + (preset ? preset.label : sel.value) + '.', 'ok');
  } catch (e) {
    setStatus('params-state', 'Preset failed: ' + e.message, 'error');
  }
}

function paramRow(spec) {
  const row = document.createElement('div');
  row.className = 'param-row';
  const label = document.createElement('label');
  label.className = 'param-label';
  label.htmlFor = 'p-' + spec.key;
  label.textContent = spec.label;
  const meta = document.createElement('span');
  meta.className = 'hint';
  const bits = [];
  if (spec.unit) bits.push(spec.unit);
  bits.push(isRestart(spec) ? 'restart' : 'live');
  meta.textContent = bits.join(' - ');
  label.appendChild(meta);
  const input = document.createElement('input');
  input.type = 'number';
  input.id = 'p-' + spec.key;
  input.className = 'param-input';
  input.dataset.key = spec.key;
  input.min = String(spec.min);
  input.max = String(spec.max);
  input.step = String(spec.step || 0.01);
  const current = state.values[spec.key];
  input.value = String(current != null ? current : spec.default);
  row.appendChild(label);
  row.appendChild(input);
  return row;
}

function buildParams() {
  const root = $('params');
  if (!root) return;
  root.textContent = '';
  if (state.specs.length === 0) {
    setStatus('params-state', 'No parameters reported.', 'error');
    return;
  }
  const groups = new Map();
  state.specs.forEach((spec) => {
    const key = spec.section || spec.group || 'Parameters';
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(spec);
  });
  groups.forEach((specs, section) => {
    const fieldset = document.createElement('fieldset');
    fieldset.className = 'param-group';
    const legend = document.createElement('legend');
    legend.textContent = section;
    fieldset.appendChild(legend);
    specs.forEach((spec) => fieldset.appendChild(paramRow(spec)));
    root.appendChild(fieldset);
  });
}

function collectParams() {
  const out = {};
  document.querySelectorAll('.param-input').forEach((inp) => {
    const v = parseFloat(inp.value);
    if (Number.isFinite(v)) out[inp.dataset.key] = v;
  });
  return out;
}

function defaultParams() {
  const out = {};
  state.specs.forEach((spec) => {
    out[spec.key] = spec.default;
  });
  return out;
}

async function applyParams(values, statusId, okMsg) {
  try {
    const res = await postJSON('/api/params', { params: values });
    if (res.values) state.values = res.values;
    if (state.values.nmj_survival_threshold != null) {
      state.threshold = Number(state.values.nmj_survival_threshold);
    }
    if (res.status) applyStatus(res.status);
    setStatus(statusId, okMsg || 'Applied.', 'ok');
    return true;
  } catch (e) {
    setStatus(statusId, 'Apply failed: ' + e.message, 'error');
    return false;
  }
}

function exportPreset() {
  const payload = { version: 1, params: collectParams() };
  const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = 'als-preset.json';
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

async function importPreset(file) {
  try {
    const parsed = JSON.parse(await file.text());
    const params = parsed.params || parsed;
    if (await applyParams(params, 'params-state', 'Imported preset.')) {
      await loadParams();
      setStatus('params-state', 'Imported preset.', 'ok');
    }
  } catch (e) {
    setStatus('params-state', 'Import failed: ' + e.message, 'error');
  }
}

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

function updateSweepProgress(p) {
  if (!p) return;
  const bar = $('sweep-progress');
  if (bar) {
    bar.max = Math.max(1, p.total || 1);
    bar.value = p.done || 0;
  }
  if (p.status === 'done') {
    setStatus('sweep-state', 'Sweep complete: ' + p.done + ' runs.', 'ok');
  } else if (p.status === 'error') {
    setStatus('sweep-state', 'Sweep error: ' + (p.error || 'unknown'), 'error');
  } else {
    setStatus('sweep-state', 'Running ' + p.done + ' of ' + p.total + ' runs.', null);
  }
}

function heatColor(t) {
  const v = Math.max(0, Math.min(1, t));
  const stops = [
    [0, 96, 42, 52],
    [0.5, 217, 164, 65],
    [1, 70, 201, 154],
  ];
  let a = stops[0];
  let b = stops[2];
  if (v <= 0.5) {
    a = stops[0];
    b = stops[1];
  } else {
    a = stops[1];
    b = stops[2];
  }
  const span = b[0] - a[0] || 1;
  const f = (v - a[0]) / span;
  const r = Math.round(a[1] + (b[1] - a[1]) * f);
  const g = Math.round(a[2] + (b[2] - a[2]) * f);
  const bl = Math.round(a[3] + (b[3] - a[3]) * f);
  return 'rgb(' + r + ',' + g + ',' + bl + ')';
}

function renderHeatmap(result) {
  const cv = $('heatmap');
  if (!cv) return;
  const cfg = result.config || {};
  const cells = result.cells || [];
  const xs = Math.max(2, cfg.stmn2_steps || 2);
  const ys = Math.max(2, cfg.snph_steps || 2);
  cv.width = 520;
  cv.height = 420;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  if (cells.length === 0) return;
  let min = Infinity;
  let max = -Infinity;
  cells.forEach((c) => {
    if (c.distal_atp < min) min = c.distal_atp;
    if (c.distal_atp > max) max = c.distal_atp;
  });
  const pad = 40;
  const gw = cv.width - pad - 16;
  const gh = cv.height - pad - 16;
  const cw = gw / xs;
  const ch = gh / ys;
  cells.forEach((c) => {
    const fx = (c.stmn2 - cfg.stmn2_min) / (cfg.stmn2_max - cfg.stmn2_min || 1);
    const fy = (c.snph - cfg.snph_min) / (cfg.snph_max - cfg.snph_min || 1);
    const xi = Math.round(fx * (xs - 1));
    const yi = (ys - 1) - Math.round(fy * (ys - 1));
    const t = (c.distal_atp - min) / (max - min || 1);
    ctx.fillStyle = heatColor(t);
    ctx.fillRect(pad + xi * cw, pad + yi * ch, Math.ceil(cw), Math.ceil(ch));
  });
  ctx.fillStyle = '#a7b3bf';
  ctx.font = '12px system-ui, sans-serif';
  ctx.fillText('STMN2', pad + gw / 2 - 22, cv.height - 8);
  ctx.save();
  ctx.translate(14, pad + gh / 2 + 34);
  ctx.rotate(-Math.PI / 2);
  ctx.fillText('SNPH anchor', 0, 0);
  ctx.restore();
  ctx.fillText('0', pad - 4, pad - 10);
  ctx.fillText('1', pad + gw - 4, pad - 10);
}

async function pollSweep(id) {
  try {
    const st = await getJSON('/api/sweep/' + encodeURIComponent(id));
    if (st.status === 'running') {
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
    if (st.status === 'done') {
      updateSweepProgress({ status: 'done', done: st.done, total: st.total });
      if (st.result) renderHeatmap(st.result);
      const link = $('csv-link');
      if (link) {
        link.href = '/api/sweep/' + encodeURIComponent(id) + '/export.csv';
        link.hidden = false;
      }
    } else {
      setStatus('sweep-state', 'Sweep error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('sweep-state', 'Sweep status unavailable: ' + e.message, 'error');
  }
}

function subscribeSweep(id) {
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

async function startSweep(ev) {
  ev.preventDefault();
  const link = $('csv-link');
  if (link) link.hidden = true;
  const bar = $('sweep-progress');
  if (bar) {
    bar.value = 0;
    bar.max = 1;
  }
  setStatus('sweep-state', 'Starting sweep', null);
  try {
    const job = await postJSON('/api/sweep', sweepConfig());
    state.sweep.id = job.id;
    subscribeSweep(job.id);
  } catch (e) {
    setStatus('sweep-state', 'Sweep failed to start: ' + e.message, 'error');
  }
}

async function loadWork() {
  setStatus('work-state', 'Loading work docs', null);
  try {
    const data = await getJSON('/api/work');
    state.work = data;
    renderMilestones(data);
    renderDocNav(data);
    renderDoc(state.activeDoc);
    const names = data.files ? Object.keys(data.files) : [];
    if (names.length === 0) setStatus('work-state', 'No work documents found.', 'error');
    else setStatus('work-state', '', null);
  } catch (e) {
    setStatus('work-state', 'Work docs unavailable: ' + e.message, 'error');
  }
}

function renderMilestones(data) {
  const root = $('milestones');
  if (!root) return;
  root.textContent = '';
  const milestones = data.milestones || [];
  if (milestones.length === 0) {
    const p = document.createElement('p');
    p.className = 'hint';
    p.textContent = 'No milestones parsed from PLAN.md.';
    root.appendChild(p);
    return;
  }
  const done = milestones.filter((m) => m.done).length;
  const summary = document.createElement('p');
  summary.className = 'hint';
  summary.textContent = done + ' of ' + milestones.length + ' milestones complete';
  root.appendChild(summary);
  const ul = document.createElement('ul');
  ul.className = 'milestone-list';
  milestones.forEach((m) => {
    const li = document.createElement('li');
    if (m.done) li.classList.add('is-done');
    const mark = document.createElement('span');
    mark.className = 'milestone-mark';
    mark.textContent = m.done ? 'done' : 'open';
    const label = document.createElement('span');
    label.textContent = m.title;
    li.appendChild(mark);
    li.appendChild(label);
    ul.appendChild(li);
  });
  root.appendChild(ul);
}

function renderDocNav(data) {
  const root = $('docnav');
  if (!root) return;
  root.textContent = '';
  const names = ['PLAN', 'PROGRESS', 'ISSUES', 'OPTIMIZATIONS', 'SIMPLIFICATIONS', 'ABSTRACTIONS'];
  names.forEach((name) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'docbtn';
    btn.setAttribute('role', 'tab');
    btn.setAttribute('aria-selected', name === state.activeDoc ? 'true' : 'false');
    btn.textContent = name;
    const doc = data.files ? data.files[name] : null;
    if (doc && doc.error) btn.classList.add('is-error');
    btn.addEventListener('click', () => {
      state.activeDoc = name;
      renderDocNav(data);
      renderDoc(name);
    });
    root.appendChild(btn);
  });
}

function renderDoc(name) {
  const root = $('work-doc');
  const data = state.work;
  if (!root || !data) return;
  root.textContent = '';
  const doc = data.files ? data.files[name] : null;
  if (!doc) {
    setStatus('work-state', 'Document ' + name + ' is missing.', 'error');
    return;
  }
  if (doc.error) {
    setStatus('work-state', doc.error, 'error');
    return;
  }
  setStatus('work-state', '', null);
  const head = document.createElement('div');
  head.className = 'dochead';
  const title = document.createElement('h3');
  title.textContent = name;
  const meta = document.createElement('span');
  meta.className = 'hint';
  meta.textContent = (doc.checkboxes || 0) + ' checkboxes, ' + (doc.done || 0) + ' done, updated ' + (doc.mtime || 'unknown');
  head.appendChild(title);
  head.appendChild(meta);
  root.appendChild(head);
  const body = document.createElement('div');
  body.className = 'docbody';
  body.innerHTML = doc.html || '';
  root.appendChild(body);
}

const DEMO_SCENARIOS = [
  { name: 'baseline', label: 'Healthy' },
  { name: 'stmn2-loss-snph-brake', label: 'ALS-like: STMN2 loss + SNPH brake' },
  { name: 'stmn2-loss-snph-release', label: 'SNPH release with STMN2 loss' },
  { name: 'dual-rescue', label: 'Dual rescue' },
];
const DEMO_SECONDS = 120;
const DEMO_SEEDS = 3;

function telemetryMean(samples) {
  const keys = ['distal_atp', 'nmj_health', 'dying_back', 'mean_track_integrity', 'jam_density', 'mito_count'];
  const out = {};
  const n = samples.length || 1;
  for (const key of keys) {
    let sum = 0;
    for (const t of samples) sum += Number(t[key]) || 0;
    out[key] = sum / n;
  }
  out.mito_count = Math.round(out.mito_count);
  return out;
}

async function runScenario(name, seed) {
  if (Number.isFinite(seed)) {
    await postJSON('/api/control', { action: 'seed', seed });
  }
  await postJSON('/api/presets/' + encodeURIComponent(name), {});
  await postJSON('/api/control', { action: 'reset' });
  await postJSON('/api/control', { action: 'step', seconds: DEMO_SECONDS });
  const st = await getJSON('/api/state');
  applyStatus(st.status);
  applyTelemetry(st.telemetry);
  return st.telemetry;
}

function addCompareRow(label, t, n) {
  const body = $('compare-body');
  if (!body) return;
  let row = null;
  for (const candidate of body.querySelectorAll('tr')) {
    if (candidate.dataset.row === label) {
      row = candidate;
      break;
    }
  }
  if (!row) {
    row = document.createElement('tr');
    row.dataset.row = label;
    for (let i = 0; i < 7; i++) row.appendChild(document.createElement('td'));
    body.appendChild(row);
  }
  const cells = row.children;
  cells[0].textContent = label + (n > 1 ? ' (n=' + n + ')' : '');
  cells[1].textContent = fix(t.distal_atp, 2);
  cells[2].textContent = fix(t.nmj_health, 2);
  cells[3].textContent = fix(t.dying_back, 2);
  cells[4].textContent = fix(t.mean_track_integrity, 2);
  cells[5].textContent = fix(t.jam_density, 2);
  const ok = (Number(t.distal_atp) || 0) >= state.threshold && (Number(t.nmj_health) || 0) >= 0.5;
  cells[6].textContent = ok ? 'Survives' : 'Collapse';
  cells[6].className = ok ? 'verdict-ok' : 'verdict-bad';
  for (let i = 1; i <= 5; i++) cells[i].className = 'num';
}

async function runDemoScenario(name, label) {
  if (state.demoBusy) return;
  state.demoBusy = true;
  setStatus('demo-state', 'Running ' + label + ' for ' + DEMO_SECONDS + ' s...', null);
  try {
    const t = await runScenario(name, null);
    addCompareRow(label, t, 1);
    await refreshHistory();
    renderAll();
    setStatus('demo-state', label + ' complete.', 'ok');
  } catch (e) {
    setStatus('demo-state', 'Scenario failed: ' + e.message, 'error');
  } finally {
    state.demoBusy = false;
  }
}

async function runComparison() {
  if (state.demoBusy) return;
  state.demoBusy = true;
  const base = Number((state.status && state.status.seed) || 1);
  try {
    for (const scenario of DEMO_SCENARIOS) {
      const samples = [];
      for (let k = 0; k < DEMO_SEEDS; k++) {
        setStatus('demo-state', 'Comparing ' + scenario.label + ', seed ' + (base + k) + ' of ' + DEMO_SEEDS + '...', null);
        samples.push(await runScenario(scenario.name, base + k));
      }
      addCompareRow(scenario.label, telemetryMean(samples), DEMO_SEEDS);
    }
    await refreshHistory();
    renderAll();
    setStatus('demo-state', 'Key comparison complete: 4 scenarios, ' + DEMO_SEEDS + ' seeds each.', 'ok');
  } catch (e) {
    setStatus('demo-state', 'Comparison failed: ' + e.message, 'error');
  } finally {
    state.demoBusy = false;
  }
}

function runPhaseMap() {
  selectTab('config');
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

function init() {
  initTabs();
  initControls();
  $('btn-apply').addEventListener('click', () => applyParams(collectParams(), 'params-state', 'Parameters applied.'));
  $('btn-defaults').addEventListener('click', async () => {
    if (await applyParams(defaultParams(), 'params-state', 'Loading defaults.')) {
      await loadParams();
      setStatus('params-state', 'Defaults applied.', 'ok');
    }
  });
  $('btn-export').addEventListener('click', exportPreset);
  $('btn-preset').addEventListener('click', applyPreset);
  $('preset-select').addEventListener('change', updatePresetDesc);
  $('import').addEventListener('change', (ev) => {
    const file = ev.target.files && ev.target.files[0];
    if (file) importPreset(file);
    ev.target.value = '';
  });
  $('sweep-form').addEventListener('submit', startSweep);
  $('btn-work-refresh').addEventListener('click', loadWork);
  document.querySelectorAll('[data-demo]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const scenario = DEMO_SCENARIOS.find((s) => s.name === btn.dataset.demo);
      runDemoScenario(btn.dataset.demo, scenario ? scenario.label : btn.dataset.demo);
    });
  });
  $('btn-compare').addEventListener('click', runComparison);
  $('btn-phase').addEventListener('click', runPhaseMap);

  selectTab('live');
  loadInitial();
  connectStream();
  getJSON('/api/version')
    .then((v) => setText($('version'), v.version ? 'v' + v.version : ''))
    .catch(() => setText($('version'), ''));
}

init();

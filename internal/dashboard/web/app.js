'use strict';

const $ = (id) => document.getElementById(id);

const state = {
  tab: 'live',
  explore: 'ablation',
  status: null,
  telemetry: null,
  geometry: { lanes: 8, bins: 400 },
  kymo: [],
  maxKymo: 600,
  follow: true,
  scrub: 0,
  lastStep: -1,
  series: { atp: [], integrity: [], jam: [] },
  pinnedSeries: null,
  hoverBin: -1,
  hoverLane: -1,
  profileLayers: { atp: true, pcr: true, stress: true, broken: true },
  specs: [],
  values: {},
  presets: [],
  threshold: 1.5,
  compareRows: [],
  pairedEffects: [],
  calibration: [],
  calibrationError: '',
  validationTargets: [],
  validationTargetsError: '',
  runs: { list: [], selected: null },
  eda: {
    id: null,
    es: null,
    timer: null,
    running: false,
    applied: null,
    result: null,
    runId: null,
    loaded: false,
    scenario: 'baseline',
  },
  sens: {
    id: null,
    es: null,
    timer: null,
    running: false,
    applied: null,
    result: null,
  },
  sensGlobal: {
    id: null,
    es: null,
    timer: null,
    running: false,
    applied: null,
    result: null,
  },
  sobol: {
    id: null,
    es: null,
    timer: null,
    running: false,
    applied: null,
    result: null,
  },
  grid: { id: null, es: null, timer: null, running: false, applied: null, result: null, runId: null, loaded: false, scenario: 'baseline' },
  horizon: { id: null, es: null, timer: null, running: false, applied: null, result: null, runId: null, loaded: false },
  conf: { id: null, es: null, timer: null, running: false, applied: null, result: null, runId: null, loaded: false },
  gly: { id: null, es: null, timer: null, running: false, applied: null, result: null, runId: null, loaded: false },
  scope: { id: null, es: null, timer: null, running: false, applied: null, result: null, runId: null, loaded: false },
  demo: {
    id: null,
    es: null,
    timer: null,
    running: false,
    mode: null,
    index: 0,
    done: [false, false, false, false],
    label: '',
    applied: null,
  },
  es: null,
  sweep: { id: null, es: null, timer: null, result: null, mode: 'mean', running: false, wallMs: null, startedAt: null },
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

const EXPLORE_GROUPS = ['ablation', 'sensitivity', 'energy', 'scope', 'confirmation'];

function exploreFromHash() {
  const m = /#explore-([a-z]+)/.exec(location.hash || '');
  return m && EXPLORE_GROUPS.includes(m[1]) ? m[1] : null;
}

function applyExploreGroup(name) {
  if (!EXPLORE_GROUPS.includes(name)) name = 'ablation';
  state.explore = name;
  document.querySelectorAll('.explore-group').forEach((g) => {
    g.hidden = g.dataset.exploreGroup !== name;
  });
  document.querySelectorAll('[data-explore]').forEach((b) => {
    b.setAttribute('aria-pressed', b.dataset.explore === name ? 'true' : 'false');
  });
}

function initExploreChips() {
  document.querySelectorAll('[data-explore]').forEach((b) => {
    b.addEventListener('click', () => {
      applyExploreGroup(b.dataset.explore);
      const hash = '#explore-' + b.dataset.explore;
      if (location.hash !== hash) location.hash = hash;
    });
  });
  applyExploreGroup(exploreFromHash() || state.explore);
  window.addEventListener('hashchange', () => {
    if (state.tab === 'explore') {
      const h = exploreFromHash();
      if (h) applyExploreGroup(h);
    }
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
  if (name === 'validation') loadValidation();
  if (name === 'explore') loadExplore();
  if (name === 'runs') loadRuns();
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
  if (state.lastStep >= 0 && Number(s.step) < state.lastStep) {
    resetView();
  }
  state.lastStep = Number(s.step);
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
  setText($('stat-truejam'), fix(t.true_jam_fraction, 3));
  setText($('stat-stationary'), fix(t.stationary_fraction, 3));
  setText($('stat-mh'), fix(t.mean_mito_health, 3));
  setText($('stat-attach'), fix((Number(t.attached_fraction) || 0) * 100, 0) + '%');
  setText($('stat-motoratp'), fix(t.motor_atp, 3));
  setText($('stat-stress'), fix(t.mean_stress, 4));
  setText($('stat-size'), fix(t.mean_size, 3));
  setText($('stat-demand'), String(t.demand_stopped || 0));
  setText($('stat-glycolysis'), fix(t.glycolysis_atp, 3));
  setText($('stat-lactate'), fix(t.mean_lactate, 3));
  setText($('stat-fused'), String(t.fused || 0));
  setText($('stat-fissioned'), String(t.fissioned || 0));
  setText($('stat-breaks'), String(t.break_events || 0));
  setText($('stat-activity'), (Number(t.activity_state) || 0).toFixed(2));
  setText($('stat-docked'), String(t.docked_count || 0));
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

function decodeBytes(v) {
  if (!v) return [];
  if (Array.isArray(v)) return v;
  if (typeof v !== 'string') return [];
  const bin = atob(v);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

function normalizeFrame(f) {
  if (!f) return null;
  return {
    step: Number(f.step),
    time: Number(f.time),
    codes: decodeBytes(f.codes),
    tracks: decodeBytes(f.tracks),
    profile: f.profile || null,
  };
}

function addFrame(f) {
  f = normalizeFrame(f);
  if (!f) return;
  const last = state.kymo[state.kymo.length - 1];
  if (last && Number(f.step) <= Number(last.step)) return;
  state.kymo.push(f);
  if (state.kymo.length > state.maxKymo) state.kymo.shift();
  if (state.follow) {
    state.scrub = state.kymo.length - 1;
    renderAxon(f);
    renderSpatialProfile(f);
  }
  renderKymo();
  updateScrubber();
}

function replaceKymo(frames) {
  if (!Array.isArray(frames)) return;
  state.kymo = frames.map(normalizeFrame).filter(Boolean);
  state.follow = true;
  state.scrub = state.kymo.length ? state.kymo.length - 1 : 0;
  const f = currentFrame();
  if (f) {
    renderAxon(f);
    renderSpatialProfile(f);
  }
  renderKymo();
  updateScrubber();
}

async function syncKymo() {
  try {
    const ky = await getJSON('/api/kymograph?limit=600');
    if (ky && Array.isArray(ky.frames)) replaceKymo(ky.frames);
  } catch (e) {
    /* keep the current frames */
  }
}

function resetView() {
  state.kymo = [];
  state.series = { atp: [], integrity: [], jam: [] };
  state.follow = true;
  state.scrub = 0;
  state.lastStep = 0;
  renderAll();
  setText($('scrub-label'), 'following live');
}

function cargoCodeColor(code) {
  switch (code) {
    case 1: return '#46c99a';
    case 2: return '#56b4e9';
    case 3: return '#cc79a7';
    case 4: return '#e69f00';
    case 5: return '#df6b55';
    default: return '#46c99a';
  }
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
      const tr = tracks[idx] || 0;
      if (tr === 0 && tracks.length > idx) {
        ctx.fillStyle = '#471522';
        ctx.fillRect(bin * cw, lane * ch, Math.ceil(cw), Math.ceil(ch));
        ctx.fillStyle = '#ff3b5c';
        ctx.fillRect(bin * cw, lane * ch + ch - 2, Math.max(1.5, cw), 2);
      } else {
        const shade = Math.round(18 + (tr / 255) * 120);
        ctx.fillStyle = 'rgb(' + shade + ',' + (shade + 4) + ',' + (shade + 8) + ')';
        ctx.fillRect(bin * cw, lane * ch, Math.ceil(cw), Math.ceil(ch));
      }
      const code = codes[idx] || 0;
      if (code) {
        ctx.fillStyle = cargoCodeColor(code);
        ctx.fillRect(bin * cw, lane * ch + ch * 0.2, Math.max(1.5, cw), Math.max(1, ch * 0.6));
      }
    }
  }
  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = (state.hoverBin + 0.5) * cw;
    ctx.strokeStyle = 'rgba(231, 235, 239, 0.75)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, 0);
    ctx.lineTo(hx, cv.height);
    ctx.stroke();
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
        ctx.fillStyle = cargoCodeColor(code);
        ctx.fillRect(bin * cw, y, Math.max(1, cw), Math.ceil(rh));
      }
    }
  }
}

function renderSpatialProfile(frame) {
  const cv = $('spatial-profile');
  if (!cv) return;
  cv.width = 1000;
  cv.height = 140;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const prof = frame && frame.profile;
  if (!prof || !prof.atp || prof.atp.length < 2) {
    ctx.fillStyle = '#a7b3bf';
    ctx.font = '12px system-ui, sans-serif';
    ctx.fillText('waiting for spatial profile', 12, 24);
    return;
  }
  const n = prof.atp.length;
  const padL = 12;
  const padR = 12;
  const padT = 10;
  const padB = 18;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;

  const drawCurve = (arr, maxVal, color) => {
    if (!arr || arr.length < 2) return;
    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.beginPath();
    for (let i = 0; i < arr.length; i++) {
      const x = padL + (i / (arr.length - 1)) * gw;
      const frac = Math.min(1, Math.max(0, (Number(arr[i]) || 0) / maxVal));
      const y = padT + gh - frac * gh;
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.stroke();
  };

  let maxATP = Math.max(state.threshold * 1.4, 3);
  for (let i = 0; i < n; i++) {
    if (prof.atp[i] > maxATP) maxATP = prof.atp[i];
  }
  if (state.profileLayers.atp) {
    const thY = padT + gh - Math.min(1, state.threshold / maxATP) * gh;
    ctx.save();
    ctx.setLineDash([4, 4]);
    ctx.strokeStyle = 'rgba(231, 235, 239, 0.45)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(padL, thY);
    ctx.lineTo(padL + gw, thY);
    ctx.stroke();
    ctx.restore();
    drawCurve(prof.atp, maxATP, '#46c99a');
  }
  if (state.profileLayers.pcr && prof.pcr) {
    let maxPcr = 5;
    for (let i = 0; i < prof.pcr.length; i++) {
      if (prof.pcr[i] > maxPcr) maxPcr = prof.pcr[i];
    }
    drawCurve(prof.pcr, maxPcr, '#56b4e9');
  }
  if (state.profileLayers.stress && prof.stress) {
    let maxSt = 0.25;
    for (let i = 0; i < prof.stress.length; i++) {
      if (prof.stress[i] > maxSt) maxSt = prof.stress[i];
    }
    drawCurve(prof.stress, maxSt, '#e69f00');
  }
  if (state.profileLayers.broken && prof.broken_frac) {
    drawCurve(prof.broken_frac, 1.0, '#ff3b5c');
  }

  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = padL + (state.hoverBin / Math.max(1, bins - 1)) * gw;
    ctx.strokeStyle = 'rgba(231, 235, 239, 0.75)';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, padT);
    ctx.lineTo(hx, padT + gh);
    ctx.stroke();
  }
  ctx.fillStyle = '#a7b3bf';
  ctx.font = '11px ui-monospace, monospace';
  ctx.fillText('Soma (0 um)', padL, cv.height - 4);
  ctx.textAlign = 'right';
  ctx.fillText('NMJ (' + fix(g.length_um || 2000, 0) + ' um)', padL + gw, cv.height - 4);
  ctx.textAlign = 'left';
}

function drawSeries(id, series, color, pinned) {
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
  if (Array.isArray(pinned)) {
    for (let i = 0; i < pinned.length; i++) if (pinned[i] > max) max = pinned[i];
  }
  const top = max > 0 ? max : 1;
  if (Array.isArray(pinned) && pinned.length >= 2) {
    ctx.save();
    ctx.setLineDash([4, 4]);
    ctx.strokeStyle = 'rgba(167, 179, 191, 0.55)';
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    for (let i = 0; i < pinned.length; i++) {
      const x = (i / (pinned.length - 1)) * (cv.width - 4) + 2;
      const y = cv.height - 4 - Math.min(1, pinned[i] / top) * (cv.height - 12);
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.stroke();
    ctx.restore();
  }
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
  const pin = state.pinnedSeries;
  drawSeries('chart-atp', state.series.atp, '#46c99a', pin ? pin.atp : null);
  drawSeries('chart-int', state.series.integrity, '#7fb2e5', pin ? pin.integrity : null);
  drawSeries('chart-jam', state.series.jam, '#d9a441', pin ? pin.jam : null);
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
  if (f) {
    renderAxon(f);
    renderSpatialProfile(f);
  }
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
    if (ky && Array.isArray(ky.frames)) replaceKymo(ky.frames);
    if (hist && Array.isArray(hist.samples)) applyHistory(hist.samples);
    updateThresholdLabels();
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
  es.addEventListener('hello', () => {
    setConn('Live', true);
    syncKymo();
  });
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
    if (f) {
      renderAxon(f);
      renderSpatialProfile(f);
    }
    updateScrubber();
  });
}

function syncQuickControls() {
  document.querySelectorAll('[data-qc]').forEach((el) => {
    const key = el.dataset.qc;
    if (state.values[key] != null) {
      el.value = String(state.values[key]);
      const valEl = $(el.id + '-val');
      if (valEl) valEl.textContent = fix(state.values[key], key === 'pcr_shuttle' || key === 'glycolysis_rate' ? 1 : 2);
    }
  });
}

function initQuickControls() {
  let timer = null;
  const pending = {};
  document.querySelectorAll('[data-qc]').forEach((el) => {
    const key = el.dataset.qc;
    el.addEventListener('input', () => {
      const v = Number(el.value);
      const valEl = $(el.id + '-val');
      if (valEl) valEl.textContent = fix(v, key === 'pcr_shuttle' || key === 'glycolysis_rate' ? 1 : 2);
      pending[key] = v;
      if (timer) clearTimeout(timer);
      timer = setTimeout(async () => {
        const patch = Object.assign({}, pending);
        for (const k of Object.keys(pending)) delete pending[k];
        if (await applyParams(patch, 'live-state', 'Live parameters updated.')) {
          Object.assign(state.values, patch);
          buildParams();
        }
      }, 120);
    });
  });
}

function updateAxonInspect() {
  const el = $('axon-inspect');
  if (!el) return;
  const f = currentFrame();
  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const binUM = Number(g.bin_um) || 5;
  if (!f || state.hoverBin < 0 || state.hoverBin >= bins) {
    setText(el, 'Hover axon or spatial profile to inspect local fields.');
    return;
  }
  const xUM = (state.hoverBin + 0.5) * binUM;
  const prof = f.profile;
  if (prof && prof.atp && prof.atp.length > 0) {
    const pb = Math.min(prof.atp.length - 1, Math.floor((state.hoverBin / bins) * prof.atp.length));
    const atp = prof.atp[pb];
    const pcr = prof.pcr ? prof.pcr[pb] : 0;
    const st = prof.stress ? prof.stress[pb] : 0;
    const br = prof.broken_frac ? prof.broken_frac[pb] : 0;
    const laneTxt = state.hoverLane >= 0 ? 'lane ' + state.hoverLane + ' | ' : '';
    setText(el, 'x ' + fix(xUM, 0) + ' um | ' + laneTxt + 'ATP ' + fix(atp, 2) + ' mM | PCr ' + fix(pcr, 2) + ' mM | stress ' + fix(st, 3) + ' | broken ' + fix(br * 100, 0) + '%');
  } else {
    setText(el, 'x ' + fix(xUM, 0) + ' um');
  }
}

function initSpatialInspect() {
  const axon = $('axon');
  const prof = $('spatial-profile');
  const onMove = (ev, isAxon) => {
    const cv = ev.currentTarget;
    const rect = cv.getBoundingClientRect();
    if (!rect.width) return;
    const g = state.geometry || {};
    const bins = Math.max(1, g.bins || 1);
    const lanes = Math.max(1, g.lanes || 1);
    const rx = Math.min(1, Math.max(0, (ev.clientX - rect.left) / rect.width));
    state.hoverBin = Math.min(bins - 1, Math.floor(rx * bins));
    if (isAxon && rect.height) {
      const ry = Math.min(1, Math.max(0, (ev.clientY - rect.top) / rect.height));
      state.hoverLane = Math.min(lanes - 1, Math.floor(ry * lanes));
    } else {
      state.hoverLane = -1;
    }
    const f = currentFrame();
    if (f) {
      renderAxon(f);
      renderSpatialProfile(f);
    }
    updateAxonInspect();
  };
  const onLeave = () => {
    state.hoverBin = -1;
    state.hoverLane = -1;
    const f = currentFrame();
    if (f) {
      renderAxon(f);
      renderSpatialProfile(f);
    }
    updateAxonInspect();
  };
  if (axon) {
    axon.addEventListener('mousemove', (ev) => onMove(ev, true));
    axon.addEventListener('mouseleave', onLeave);
  }
  if (prof) {
    prof.addEventListener('mousemove', (ev) => onMove(ev, false));
    prof.addEventListener('mouseleave', onLeave);
  }
  const toggleMap = [['prof-atp', 'atp'], ['prof-pcr', 'pcr'], ['prof-stress', 'stress'], ['prof-broken', 'broken']];
  toggleMap.forEach(([id, key]) => {
    const box = $(id);
    if (!box) return;
    box.addEventListener('change', () => {
      state.profileLayers[key] = !!box.checked;
      const f = currentFrame();
      if (f) renderSpatialProfile(f);
    });
  });
  const pinBtn = $('btn-pin-trace');
  const clearBtn = $('btn-clear-trace');
  if (pinBtn) {
    pinBtn.addEventListener('click', () => {
      state.pinnedSeries = {
        atp: state.series.atp.slice(),
        integrity: state.series.integrity.slice(),
        jam: state.series.jam.slice(),
      };
      if (clearBtn) clearBtn.hidden = false;
      renderCharts();
    });
  }
  if (clearBtn) {
    clearBtn.addEventListener('click', () => {
      state.pinnedSeries = null;
      clearBtn.hidden = true;
      renderCharts();
    });
  }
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
    syncQuickControls();
    updateThresholdLabels();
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
    syncQuickControls();
    updateThresholdLabels();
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
    updateThresholdLabels();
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

function setSweepBusy(busy) {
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

function renderHeatData(cells) {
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

function renderBoundaryBody(bodyId, boundary) {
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
      ctx.fillStyle = 'rgba(11,14,17,0.78)';
      ctx.fillRect(x + cw / 2 - tw / 2 - 4, y + ch / 2 - 9, tw + 8, 18);
      ctx.fillStyle = '#f2f5f7';
      ctx.fillText(label, x + cw / 2, y + ch / 2);
    }
    ctx.strokeStyle = 'rgba(11,14,17,0.35)';
    ctx.strokeRect(x, y, Math.ceil(cw), Math.ceil(ch));
  });

  ctx.fillStyle = '#a7b3bf';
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

function initHeatmapInspect() {
  const cv = $('heatmap');
  if (!cv) return;
  cv.addEventListener('mousemove', (ev) => {
    const c = heatmapCellAt(ev);
    if (!c) {
      setText($('heat-inspect'), 'Hover a cell for values. Click a cell to load into Live simulation.');
      return;
    }
    const st = c.stats || {};
    setText($('heat-inspect'), 'STMN2 ' + fix(c.stmn2, 2) + ' | SNPH ' + fix(c.snph, 2) + ' | ATP ' + fix(c.distal_atp, 2) + ' mM | survival ' + fix((Number(st.survival_fraction) || 0) * 100, 0) + '%');
  });
  cv.addEventListener('mouseleave', () => {
    setText($('heat-inspect'), 'Hover a cell for values. Click a cell to load into Live simulation.');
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
    if (await applyParams(patch, 'live-state', 'Loaded STMN2 ' + fix(patch.stmn2, 2) + ', SNPH ' + fix(patch.snph_anchor, 2) + ' from phase map.')) {
      Object.assign(state.values, patch);
      buildParams();
      syncQuickControls();
      selectTab('live');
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
      renderRepro();
      if (state.tab === 'runs') setTimeout(loadRuns, 300);
    } else if (st.status === 'cancelled') {
      updateSweepProgress({ status: 'cancelled', done: st.done, total: st.total });
      const link = $('csv-link');
      if (link) link.hidden = true;
      const runs = $('runs-csv-link');
      if (runs) runs.hidden = true;
      renderRepro();
    } else {
      updateSweepProgress({ status: 'error', done: st.done, total: st.total, error: st.error });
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

async function cancelSweep() {
  if (!state.sweep.id || !state.sweep.running) return;
  try {
    await postJSON('/api/sweep/' + encodeURIComponent(state.sweep.id) + '/cancel', {});
    setStatus('sweep-state', 'Cancelling sweep...', null);
  } catch (e) {
    setStatus('sweep-state', 'Cancel failed: ' + e.message, 'error');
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

const DEMO_STEPS = [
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

function updateThresholdLabels() {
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

function setHeatMode(mode) {
  state.sweep.mode = mode === 'survival' ? 'survival' : 'mean';
  document.querySelectorAll('[data-heat-mode]').forEach((b) => {
    b.classList.toggle('is-active', b.dataset.heatMode === state.sweep.mode);
  });
  updateThresholdLabels();
}

function setDemoStep(index) {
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

function updateDemoButtons() {
  const busy = state.demo.running;
  const idx = state.demo.index;
  const start = $('btn-demo-start');
  const next = $('btn-demo-next');
  const reset = $('btn-demo-reset');
  if (start) start.disabled = busy;
  if (next) next.disabled = busy || idx >= DEMO_STEPS.length;
  if (reset) reset.disabled = busy;
}

function setDemoBusy(busy) {
  state.demo.running = busy;
  const ids = [
    'btn-play', 'btn-step', 'btn-reset', 'btn-seed', 'seed', 'speed',
    'btn-apply', 'btn-defaults', 'btn-export', 'btn-preset', 'preset-select',
    'btn-sweep', 'btn-compare', 'btn-phase', 'btn-compare-clear', 'btn-compare-csv',
    'btn-validation-run', 'btn-eda-start', 'eda-seeds', 'eda-duration', 'eda-seed', 'eda-scenario',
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
  const edaCancel = $('btn-eda-cancel');
  if (edaCancel) edaCancel.hidden = !busy;
  const sensCancel = $('btn-sens-cancel');
  if (sensCancel) sensCancel.hidden = !busy;
  const sensGlobalCancel = $('btn-sens-global-cancel');
  if (sensGlobalCancel) sensGlobalCancel.hidden = !busy;
  const sobolCancel = $('btn-sens-sobol-cancel');
  if (sobolCancel) sobolCancel.hidden = !busy;
  for (const id of ['btn-pcr-cancel', 'btn-horizon-cancel', 'btn-conf-cancel', 'btn-gly-cancel', 'btn-scope-cancel']) {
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
    if (p.status === 'done') {
      label.textContent = 'complete';
    } else if (p.status === 'cancelled') {
      label.textContent = 'cancelled';
    } else if (p.status === 'error') {
      label.textContent = 'error';
    } else {
      label.textContent = 'step ' + Math.min(total, step + 1) + ' of ' + total + ' - sim ' + fix(sim, 0) + ' / ' + fix(dur, 0) + ' s';
    }
  }
}

function updateDemoProgressFromStatus(st) {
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

function renderCompareTable() {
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

function renderPairedBody(bodyId, effects) {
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

function renderPairedEffects() {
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

function updateTakeaway() {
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

function clearCompare() {
  state.compareRows = [];
  state.pairedEffects = [];
  state.demo.done = [false, false, false, false];
  renderCompareTable();
  renderPairedEffects();
  updateTakeaway();
  setDemoStep(0);
  renderRepro();
}

function applyDemoResults(st) {
  if (!st || !Array.isArray(st.results) || st.results.length === 0) return;
  const first = st.results[0];
  if (first && Number.isFinite(Number(first.threshold))) {
    state.threshold = Number(first.threshold);
    updateThresholdLabels();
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
    renderRepro();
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
    renderRepro();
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
      nmj_health: r.nmj_health,
      dying_back: r.dying_back,
      mean_track_integrity: r.mean_track_integrity,
      jam_density: r.jam_density,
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
  renderRepro();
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
    await refreshHistory();
    renderAll();
    if (state.tab === 'runs') setTimeout(loadRuns, 300);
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

function subscribeDemo(id) {
  closeDemoStream();
  const es = new EventSource('/api/demo/' + encodeURIComponent(id) + '/events');
  state.demo.es = es;
  es.addEventListener('progress', (ev) => {
    try {
      const p = JSON.parse(ev.data);
      updateDemoProgress(p);
      if (p.phase === 'start') {
        resetView();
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

function runGuidedStep(index) {
  if (index < 0 || index >= DEMO_STEPS.length || state.demo.running) return;
  const step = DEMO_STEPS[index];
  state.demo.index = index;
  setDemoStep(index);
  startDemoJob([{ label: step.label, preset: step.key, seed: currentSeed(), duration_s: DEMO_SECONDS, pace: DEMO_PACE }], 'guided');
}

function startGuidedDemo() {
  if (state.demo.running) return;
  clearCompare();
  state.demo.done = [false, false, false, false];
  runGuidedStep(0);
}

function runOneScenario(name, label) {
  if (state.demo.running) return;
  startDemoJob([{ label: label, preset: name, seed: currentSeed(), duration_s: DEMO_SECONDS, pace: DEMO_PACE }], 'single');
}

function runComparison() {
  runComparisonSeeds(DEMO_SEEDS, 'comparison');
}

function runValidationComparison() {
  if (state.demo.running) return;
  selectTab('live');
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

async function cancelDemo() {
  if (!state.demo.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.demo.id) + '/cancel', {});
    setStatus('demo-state', 'Cancelling...', null);
  } catch (e) {
    setStatus('demo-state', 'Cancel failed: ' + e.message, 'error');
  }
}

async function resetDemo() {
  if (state.demo.running) return;
  clearCompare();
  state.demo.done = [false, false, false, false];
  setDemoStep(0);
  try {
    await postJSON('/api/presets/baseline', {});
    const st = await postJSON('/api/control', { action: 'reset' });
    if (st && st.status) applyStatus(st.status);
    if (st && st.telemetry) applyTelemetry(st.telemetry);
    resetView();
    setStatus('demo-state', 'Demo reset to the baseline.', 'ok');
  } catch (e) {
    setStatus('demo-state', 'Reset failed: ' + e.message, 'error');
  }
}

function downloadCompareCSV() {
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

async function resumeActiveDemo() {
  try {
    const r = await fetch('/api/demo/active', { headers: { Accept: 'application/json' } });
    if (r.status === 204 || !r.ok) return;
    const st = await r.json();
    if (!st || !st.id) return;
    if (st.label === 'glycolysis-2x2') {
      state.gly.id = st.id;
      state.gly.running = st.status === 'running';
      setDemoBusy(state.gly.running);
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
      setDemoBusy(state.scope.running);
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
      setDemoBusy(state.conf.running);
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
      setDemoBusy(target.running);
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
      setDemoBusy(state.sobol.running);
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
      setDemoBusy(state.sensGlobal.running);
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
      setDemoBusy(state.sens.running);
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
      setDemoBusy(state.eda.running);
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
    setDemoBusy(state.demo.running);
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

function runPhaseMap() {
  if (state.demo.running) return;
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

async function loadCalibration() {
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

function renderCalibration() {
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
}

async function loadValidationTargets() {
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

function validationTargetText(t) {
  if (t.has_value && t.has_range) return fix(t.value, 2) + ' (' + fix(t.min, 2) + ' to ' + fix(t.max, 2) + ')';
  if (t.has_value) return fix(t.value, 2);
  if (t.has_range) return fix(t.min, 2) + ' to ' + fix(t.max, 2);
  return 'directional';
}

function renderValidationTargets() {
  const body = $('validation-targets-body');
  if (!body) return;
  body.textContent = '';
  if (state.validationTargetsError) {
    setStatus('validation-targets-state', 'Validation targets unavailable: ' + state.validationTargetsError, 'error');
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 7;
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
    td.colSpan = 7;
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
    for (const value of [t.phenotype, t.condition, validationTargetText(t), t.unit, t.evidence_class, t.source]) {
      const td = document.createElement('td');
      td.textContent = value || '-';
      if (value === t.source) td.className = 'hint';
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

async function runScorecard() {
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
    setStatus('validation-targets-state', 'Scorecard: ' + card.passed + '/' + card.total + ' passed, ' + card.deviations + ' deviations (' + card.seeds + ' seeds, ' + card.duration_s + ' s).', card.deviations === 0 ? 'ok' : null);
  } catch (err) {
    setStatus('validation-targets-state', 'Scorecard failed: ' + (err.message || err), 'error');
  }
}

async function loadValidation() {
  if (state.specs.length === 0 || Object.keys(state.values).length === 0) {
    await loadParams();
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

async function refreshValidation() {
  await loadParams();
  await loadValidationTargets();
  await loadCalibration();
  renderRepro();
}

function renderRepro() {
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
  renderBoundaryBody('validation-boundary-body', res ? res.boundary : []);
  renderPairedBody('validation-paired-body', state.pairedEffects);
}

function downloadText(name, text, type) {
  const blob = new Blob([text], { type: type || 'text/plain' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function downloadValidationReport() {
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

const RUN_KIND_ABLATION = 'ablation';

function emptyBody(bodyId, cols, text) {
  const body = $(bodyId);
  if (!body) return;
  body.textContent = '';
  const tr = document.createElement('tr');
  const td = document.createElement('td');
  td.colSpan = cols;
  td.className = 'hint';
  td.textContent = text;
  tr.appendChild(td);
  body.appendChild(tr);
}

function setEDALinks(runId) {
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

async function loadExplore() {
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

function renderEDA() {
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

function drawEDADistribution() {
  const cv = $('eda-distribution');
  if (!cv) return;
  cv.width = 1000;
  cv.height = 260;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.eda.result;
  const groups = (res && Array.isArray(res.groups) ? res.groups : []).filter((g) => g.scenario === state.eda.scenario);
  if (groups.length === 0) {
    ctx.fillStyle = '#a7b3bf';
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
  ctx.strokeStyle = '#d9a441';
  ctx.lineWidth = 2;
  ctx.beginPath();
  ctx.moveTo(thresholdX, top - 4);
  ctx.lineTo(thresholdX, cv.height - bottom + 4);
  ctx.stroke();
  ctx.fillStyle = '#a7b3bf';
  ctx.font = '12px system-ui, sans-serif';
  ctx.fillText('threshold ' + fix(threshold, 2), thresholdX + 6, cv.height - 8);
  groups.forEach((g, i) => {
    const q = g.distal_atp_quantiles || {};
    const y = top + rowH * i + rowH / 2;
    ctx.fillStyle = '#e7ebef';
    ctx.font = '13px system-ui, sans-serif';
    ctx.textAlign = 'right';
    ctx.fillText(g.config_label || g.config, left - 12, y + 4);
    ctx.textAlign = 'left';
    ctx.fillStyle = '#46c99a';
    ctx.fillRect(x(q.p10), y - 7, Math.max(2, x(q.p90) - x(q.p10)), 14);
    ctx.fillStyle = '#f2f5f7';
    ctx.fillRect(x(q.p50) - 1, y - 11, 2, 22);
    ctx.fillStyle = '#a7b3bf';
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

function closeEDAStream() {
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
    updateThresholdLabels();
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
    setDemoBusy(false);
    applyEDAResults(st);
    if (st.status === 'done') {
      setStatus('eda-state', 'Ablation complete: ' + (st.total || st.done || 0) + ' runs.', 'ok');
      refreshEDALinks();
      if (state.tab === 'runs') setTimeout(loadRuns, 300);
    } else if (st.status === 'cancelled') {
      setStatus('eda-state', 'Ablation cancelled.', null);
    } else {
      setStatus('eda-state', 'Ablation error: ' + (st.error || 'unknown'), 'error');
    }
  } catch (e) {
    setStatus('eda-state', 'Ablation status unavailable: ' + e.message, 'error');
  }
}

function subscribeEDA(id) {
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

async function startAblation(ev) {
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
    setDemoBusy(true);
    state.eda.running = true;
    const job = await postJSON('/api/eda/ablation', { seeds: seeds, base_seed: baseSeed, duration_s: duration });
    state.eda.id = job.id;
    subscribeEDA(job.id);
    setStatus('eda-state', 'Running ablation: 5 configurations, 4 scenarios, ' + seeds + ' seeds each...', null);
  } catch (e) {
    state.eda.running = false;
    setDemoBusy(false);
    setStatus('eda-state', 'Ablation failed to start: ' + e.message, 'error');
  }
}

async function cancelAblation() {
  if (!state.eda.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.eda.id) + '/cancel', {});
    setStatus('eda-state', 'Cancelling ablation...', null);
  } catch (e) {
    setStatus('eda-state', 'Cancel failed: ' + e.message, 'error');
  }
}

function renderSensitivity() {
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
    setDemoBusy(false);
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

async function startSensitivity(ev) {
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
    setDemoBusy(true);
    state.sens.running = true;
    const job = await postJSON('/api/sensitivity', { seeds: seeds, base_seed: baseSeed, duration_s: duration });
    state.sens.id = job.id;
    subscribeSens(job.id);
    setStatus('sens-state', 'Running sensitivity: live parameters at low/base/high, ' + seeds + ' seeds each...', null);
  } catch (e) {
    state.sens.running = false;
    setDemoBusy(false);
    setStatus('sens-state', 'Sensitivity failed to start: ' + e.message, 'error');
  }
}

async function cancelSensitivity() {
  if (!state.sens.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.sens.id) + '/cancel', {});
    setStatus('sens-state', 'Cancelling sensitivity...', null);
  } catch (e) {
    setStatus('sens-state', 'Cancel failed: ' + e.message, 'error');
  }
}

function renderGlobalSensitivity() {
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
    setDemoBusy(false);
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

async function startGlobalSensitivity(ev) {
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
    setDemoBusy(true);
    state.sensGlobal.running = true;
    const job = await postJSON('/api/sensitivity/global', { samples: samples, base_seed: baseSeed, duration_s: duration });
    state.sensGlobal.id = job.id;
    subscribeGlobal(job.id);
    setStatus('sens-global-state', 'Running global sensitivity: ' + samples + ' Latin hypercube samples...', null);
  } catch (e) {
    state.sensGlobal.running = false;
    setDemoBusy(false);
    setStatus('sens-global-state', 'Global sensitivity failed to start: ' + e.message, 'error');
  }
}

async function cancelGlobalSensitivity() {
  if (!state.sensGlobal.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(state.sensGlobal.id) + '/cancel', {});
    setStatus('sens-global-state', 'Cancelling global sensitivity...', null);
  } catch (e) {
    setStatus('sens-global-state', 'Cancel failed: ' + e.message, 'error');
  }
}

function renderSobol() {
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
    setDemoBusy(false);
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

async function startSobolSensitivity(ev) {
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
    setDemoBusy(true);
    state.sobol.running = true;
    const job = await postJSON('/api/sensitivity/sobol', { base_samples: samples, repeats: repeats, base_seed: baseSeed, duration_s: duration, group: group });
    state.sobol.id = job.id;
    subscribeSobol(job.id);
    setStatus('sens-sobol-state', 'Running Sobol sensitivity (' + group + '): ' + samples + ' base samples x ' + repeats + ' shifts...', null);
  } catch (e) {
    state.sobol.running = false;
    setDemoBusy(false);
    setStatus('sens-sobol-state', 'Sobol sensitivity failed to start: ' + e.message, 'error');
  }
}

async function cancelSobolSensitivity() {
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
      setDemoBusy(false);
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
    setDemoBusy(true);
    stateObj.running = true;
    const job = await postJSON(endpoint, body);
    stateObj.id = job.id;
    watchJob(stateObj, job.id, prefix);
    setStatus(prefix + '-state', labelText, null);
  } catch (e) {
    stateObj.running = false;
    setDemoBusy(false);
    setStatus(prefix + '-state', 'Failed to start: ' + e.message, 'error');
  }
}

async function cancelPanelJob(prefix, stateObj) {
  if (!stateObj.id) return;
  try {
    await postJSON('/api/demo/' + encodeURIComponent(stateObj.id) + '/cancel', {});
    setStatus(prefix + '-state', 'Cancelling...', null);
  } catch (e) {
    setStatus(prefix + '-state', 'Cancel failed: ' + e.message, 'error');
  }
}

function renderJobs() {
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

function drawPCrHeatmap() {
  const cv = $('pcr-heatmap');
  if (!cv) return;
  cv.width = 1000;
  cv.height = 320;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.grid.result;
  const cells = (res && res.cells ? res.cells : []).filter((c) => c.scenario === state.grid.scenario);
  if (cells.length === 0) {
    ctx.fillStyle = '#a7b3bf';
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
  ctx.fillStyle = '#e7ebef';
  ctx.font = '13px system-ui, sans-serif';
  ctx.textAlign = 'center';
  rates.forEach((r, j) => ctx.fillText(fix(r, 1) + '/s', left + cellW * j + cellW / 2, top - 12));
  ctx.textAlign = 'left';
  ctx.fillText('shuttle rate', left, 16);
  caps.forEach((cap, i) => {
    const y = top + i * cellH;
    ctx.fillStyle = '#e7ebef';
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
      ctx.fillStyle = '#0b0e11';
      ctx.font = '12px ui-monospace, monospace';
      ctx.fillText(c ? fix(v, 2) : '-', x + 8, y + cellH / 2 + 4);
    });
  });
  ctx.fillStyle = '#a7b3bf';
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

function drawScopeHeatmap() {
  const cv = $('scope-heatmap');
  if (!cv) return;
  cv.width = 1000;
  cv.height = 340;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = '#0b0e11';
  ctx.fillRect(0, 0, cv.width, cv.height);
  const res = state.scope.result;
  const cells = res && Array.isArray(res.effects) ? res.effects.filter((e) => e.family === 'cell') : [];
  if (cells.length === 0) {
    ctx.fillStyle = '#a7b3bf';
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
  ctx.fillStyle = '#e7ebef';
  ctx.font = '13px system-ui, sans-serif';
  ctx.textAlign = 'center';
  stmn2.forEach((s, j) => ctx.fillText(fix(s, 2), left + cellW * j + cellW / 2, top - 12));
  ctx.textAlign = 'left';
  ctx.fillText('STMN2', left, 16);
  lengths.forEach((len, i) => {
    const y = top + i * cellH;
    ctx.fillStyle = '#e7ebef';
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
      ctx.fillStyle = '#e7ebef';
      ctx.font = '12px ui-monospace, monospace';
      ctx.fillText(e ? fix(v, 2) : '-', left + cellW * j + 12, y + cellH / 2 + 4);
    });
  });
  ctx.fillStyle = '#a7b3bf';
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

function startScope(ev) {
  const stage = $('scope-stage').value || 'h5-core';
  const seeds = Math.min(128, Math.max(1, parseInt($('scope-seeds').value, 10) || 64));
  const duration = Math.min(600, Math.max(1, parseFloat($('scope-duration').value) || 120));
  const seed = Math.max(1, parseInt($('scope-seed').value, 10) || 801);
  return startPanelJob(ev, 'scope', '/api/eda/scope-grid', state.scope, { stage: stage, seeds: seeds, base_seed: seed, duration_s: duration }, 'Running ' + stage + ': 18 cells, ' + seeds + ' seeds per cell...');
}

function startPCrGrid(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('pcr-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('pcr-duration').value) || 120));
  const seed = Math.max(1, parseInt($('pcr-seed').value, 10) || 1);
  return startPanelJob(ev, 'pcr', '/api/eda/pcr-grid', state.grid, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running PCr grid: 4 capacities by 4 shuttle rates by 3 scenarios...');
}

function startHorizon(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('horizon-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('horizon-duration').value) || 120));
  const seed = Math.max(1, parseInt($('horizon-seed').value, 10) || 1);
  return startPanelJob(ev, 'horizon', '/api/eda/horizon', state.horizon, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running horizon probe: 3 axon lengths by 2 supply modes...');
}


function renderConfirmation() {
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
    if (effects.length === 0) emptyBody('conf-effect-body', 7, 'No confirmation run yet.');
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

function startConfirmation(ev) {
  const seeds = Math.min(400, Math.max(1, parseInt($('conf-seeds').value, 10) || 310));
  const duration = Math.min(600, Math.max(1, parseFloat($('conf-duration').value) || 120));
  const seed = Math.max(101, parseInt($('conf-seed').value, 10) || 201);
  return startPanelJob(ev, 'conf', '/api/eda/confirmation', state.conf, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running held-out confirmation on seeds ' + seed + ' to ' + (seed + seeds - 1) + '...');
}

function setupAboutToggle() {
  const lay = $('about-lay');
  const expert = $('about-expert');
  const layCopy = $('about-lay-copy');
  const expertCopy = $('about-expert-copy');
  if (!lay || !expert || !layCopy || !expertCopy) return;
  const show = (plain) => {
    layCopy.hidden = !plain;
    expertCopy.hidden = plain;
    lay.setAttribute('aria-pressed', plain ? 'true' : 'false');
    expert.setAttribute('aria-pressed', plain ? 'false' : 'true');
  };
  lay.addEventListener('click', () => show(true));
  expert.addEventListener('click', () => show(false));
}


function renderGlycolysis() {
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

function startGlycolysis(ev) {
  const seeds = Math.min(10, Math.max(1, parseInt($('gly-seeds').value, 10) || 10));
  const duration = Math.min(600, Math.max(1, parseFloat($('gly-duration').value) || 120));
  const seed = Math.max(1, parseInt($('gly-seed').value, 10) || 1);
  return startPanelJob(ev, 'gly', '/api/eda/glycolysis', state.gly, { seeds: seeds, base_seed: seed, duration_s: duration }, 'Running glycolysis 2x2 in the parking desert...');
}

const RUN_KIND_SWEEP = 'sweep';
const RUN_KIND_COMPARISON = 'comparison';

function shortHash(h) {
  return h ? h.slice(0, 12) : '-';
}

function setTableHead(id, labels) {
  const head = $(id);
  if (!head) return;
  head.textContent = '';
  const tr = document.createElement('tr');
  for (const label of labels) {
    const th = document.createElement('th');
    th.scope = 'col';
    th.textContent = label;
    tr.appendChild(th);
  }
  head.appendChild(tr);
}

async function loadRuns() {
  setStatus('runs-state', 'Loading runs', null);
  try {
    const data = await getJSON('/api/runs');
    state.runs.list = Array.isArray(data.runs) ? data.runs : [];
    renderRuns();
  } catch (e) {
    setStatus('runs-state', 'Runs unavailable: ' + e.message, 'error');
  }
}

function renderRuns() {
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

function renderRunDetail() {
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

function renderCompareSelect() {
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

function useRunInValidation(rec) {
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
    updateThresholdLabels();
    renderHeatmap(state.sweep.result);
    renderRepro();
    selectTab('validation');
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
    updateThresholdLabels();
    renderCompareTable();
    renderPairedEffects();
    updateTakeaway();
    renderRepro();
    selectTab('validation');
  } else if (rec.kind === RUN_KIND_ABLATION && rec.eda) {
    state.eda.result = rec.eda;
    state.eda.loaded = true;
    setEDALinks(rec.id);
    renderEDA();
    selectTab('explore');
    setStatus('run-detail-state', 'Loaded ' + rec.id + ' into Explore.', 'ok');
    return;
  } else {
    setStatus('run-detail-state', 'This run has no summary to load.', 'error');
    return;
  }
  setStatus('run-detail-state', 'Loaded ' + rec.id + ' into Validation.', 'ok');
}

async function replayRun(rec) {
  if (!rec) return;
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
      renderHeatData([]);
      renderBoundaryBody('boundary-body', []);
      setSweepBusy(true);
      subscribeSweep(res.id);
      selectTab('config');
      setStatus('sweep-state', 'Replaying saved sweep...', null);
    } else if (res.kind === RUN_KIND_ABLATION) {
      closeEDAStream();
      state.eda.id = res.id;
      state.eda.running = true;
      state.eda.applied = null;
      state.eda.result = null;
      state.eda.loaded = true;
      setEDALinks(null);
      renderEDA();
      setDemoBusy(true);
      subscribeEDA(res.id);
      selectTab('explore');
      setStatus('eda-state', 'Replaying saved ablation...', null);
    } else {
      clearCompare();
      state.demo.id = res.id;
      state.demo.mode = 'comparison';
      state.demo.running = true;
      state.demo.applied = null;
      setDemoBusy(true);
      subscribeDemo(res.id);
      selectTab('live');
      setStatus('demo-state', 'Replaying saved comparison...', null);
    }
    setStatus('run-detail-state', 'Replay started: ' + res.id + '.', 'ok');
  } catch (e) {
    setStatus('run-detail-state', 'Replay failed: ' + e.message, 'error');
  }
}

async function deleteRun(rec) {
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

async function compareRuns() {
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

function init() {
  initTabs();
  initExploreChips();
  initControls();
  initQuickControls();
  initSpatialInspect();
  initHeatmapInspect();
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
      const step = DEMO_STEPS.find((s) => s.key === btn.dataset.demo);
      runOneScenario(btn.dataset.demo, step ? step.label : btn.dataset.demo);
    });
  });
  $('btn-demo-start').addEventListener('click', startGuidedDemo);
  $('btn-demo-next').addEventListener('click', () => runGuidedStep(state.demo.index));
  $('btn-demo-reset').addEventListener('click', resetDemo);
  $('btn-demo-cancel').addEventListener('click', cancelDemo);
  $('btn-compare').addEventListener('click', runComparison);
  $('btn-compare-clear').addEventListener('click', () => {
    clearCompare();
    setStatus('demo-state', 'Comparison rows cleared.', null);
  });
  $('btn-compare-csv').addEventListener('click', downloadCompareCSV);
  $('btn-phase').addEventListener('click', runPhaseMap);
  $('btn-sweep-cancel').addEventListener('click', cancelSweep);
  document.querySelectorAll('[data-heat-mode]').forEach((btn) => {
    btn.addEventListener('click', () => setHeatMode(btn.dataset.heatMode));
  });
  $('btn-validation-refresh').addEventListener('click', refreshValidation);
  if ($('btn-scorecard-run')) {
    $('btn-scorecard-run').addEventListener('click', runScorecard);
  }
  $('btn-validation-run').addEventListener('click', runValidationComparison);
  $('btn-validation-report').addEventListener('click', downloadValidationReport);
  $('btn-runs-refresh').addEventListener('click', loadRuns);
  $('btn-run-use').addEventListener('click', () => useRunInValidation(state.runs.selected));
  $('btn-run-replay').addEventListener('click', () => replayRun(state.runs.selected));
  $('btn-run-delete').addEventListener('click', () => deleteRun(state.runs.selected));
  $('btn-run-compare').addEventListener('click', compareRuns);
  $('eda-form').addEventListener('submit', startAblation);
  $('btn-eda-cancel').addEventListener('click', cancelAblation);
  $('sens-form').addEventListener('submit', startSensitivity);
  $('btn-sens-cancel').addEventListener('click', cancelSensitivity);
  $('sens-global-form').addEventListener('submit', startGlobalSensitivity);
  $('btn-sens-global-cancel').addEventListener('click', cancelGlobalSensitivity);
  $('sens-sobol-form').addEventListener('submit', startSobolSensitivity);
  $('btn-sens-sobol-cancel').addEventListener('click', cancelSobolSensitivity);
  $('pcr-form').addEventListener('submit', startPCrGrid);
  $('btn-pcr-cancel').addEventListener('click', () => cancelPanelJob('pcr', state.grid));
  $('scope-form').addEventListener('submit', startScope);
  $('btn-scope-cancel').addEventListener('click', () => cancelPanelJob('scope', state.scope));
  $('pcr-scenario').addEventListener('change', (ev) => {
    state.grid.scenario = ev.target.value;
    drawPCrHeatmap();
  });
  $('horizon-form').addEventListener('submit', startHorizon);
  $('btn-horizon-cancel').addEventListener('click', () => cancelPanelJob('horizon', state.horizon));
  $('conf-form').addEventListener('submit', startConfirmation);
  $('btn-conf-cancel').addEventListener('click', () => cancelPanelJob('conf', state.conf));
  $('gly-form').addEventListener('submit', startGlycolysis);
  $('btn-gly-cancel').addEventListener('click', () => cancelPanelJob('gly', state.gly));
  setupAboutToggle();
  $('eda-scenario').addEventListener('change', (ev) => {
    state.eda.scenario = ev.target.value;
    drawEDADistribution();
  });

  selectTab('live');
  renderCompareTable();
  renderHeatData([]);
  renderBoundaryBody('boundary-body', []);
  renderBoundaryBody('validation-boundary-body', []);
  renderPairedEffects();
  renderRepro();
  renderCalibration();
  renderRunDetail();
  renderCompareSelect();
  renderEDA();
  renderSensitivity();
  renderGlobalSensitivity();
  renderSobol();
  renderJobs();
  renderConfirmation();
  renderGlycolysis();
  setDemoStep(0);
  updateThresholdLabels();
  loadInitial();
  connectStream();
  resumeActiveDemo();
  getJSON('/api/version')
    .then((v) => setText($('version'), v.version ? 'v' + v.version : ''))
    .catch(() => setText($('version'), ''));
}

init();

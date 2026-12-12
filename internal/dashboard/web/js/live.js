import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';
import { canvasPalette } from './theme.js';

export function setConn(text, ok) {
  const el = $('conn');
  if (!el) return;
  el.textContent = text;
  el.classList.toggle('is-ok', !!ok);
  el.classList.toggle('is-error', !ok);
}

export function applyStatus(s) {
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

export function applyTelemetry(t) {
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

export function setSurvival(t) {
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

export function resetView() {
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

export function renderAxon(frame) {
  const cv = $('axon');
  if (!cv) return;
  const pal = canvasPalette();
  const g = state.geometry || {};
  const lanes = Math.max(1, g.lanes || 1);
  const bins = Math.max(1, g.bins || 1);
  cv.width = 1000;
  cv.height = Math.max(80, lanes * 18 + 2);
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  if (!frame) return;
  const cw = cv.width / bins;
  const ch = cv.height / lanes;
  const tracks = frame.tracks || [];
  const codes = frame.codes || [];
  for (let lane = 0; lane < lanes; lane++) {
    for (let bin = 0; bin < bins; bin++) {
      const idx = lane * bins + bin;
      const tr = tracks[idx] || 0;
      if (tr === 0 && tracks.length > idx) {
        ctx.fillStyle = pal.brokenBg;
        ctx.fillRect(bin * cw, lane * ch, Math.ceil(cw), Math.ceil(ch));
        ctx.fillStyle = pal.brokenEdge;
        ctx.fillRect(bin * cw, lane * ch + ch - 2, Math.max(1.5, cw), 2);
      } else {
        const shade = pal.light
          ? Math.round(118 + (tr / 255) * 112)
          : Math.round(18 + (tr / 255) * 120);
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
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, 0);
    ctx.lineTo(hx, cv.height);
    ctx.stroke();
  }
}

export function renderKymo() {
  const cv = $('kymo');
  if (!cv) return;
  const pal = canvasPalette();
  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const lanes = Math.max(1, g.lanes || 1);
  cv.width = 1000;
  cv.height = 360;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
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

export function renderSpatialProfile(frame) {
  const cv = $('spatial-profile');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 140;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  const prof = frame && frame.profile;
  if (!prof || !prof.atp || prof.atp.length < 2) {
    ctx.fillStyle = pal.muted;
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
    ctx.strokeStyle = pal.guide;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(padL, thY);
    ctx.lineTo(padL + gw, thY);
    ctx.stroke();
    ctx.restore();
    drawCurve(prof.atp, maxATP, pal.atpLine);
  }
  if (state.profileLayers.pcr && prof.pcr) {
    let maxPcr = 5;
    for (let i = 0; i < prof.pcr.length; i++) {
      if (prof.pcr[i] > maxPcr) maxPcr = prof.pcr[i];
    }
    drawCurve(prof.pcr, maxPcr, '#0284c7');
  }
  if (state.profileLayers.stress && prof.stress) {
    let maxSt = 0.25;
    for (let i = 0; i < prof.stress.length; i++) {
      if (prof.stress[i] > maxSt) maxSt = prof.stress[i];
    }
    drawCurve(prof.stress, maxSt, pal.jamLine);
  }
  if (state.profileLayers.broken && prof.broken_frac) {
    drawCurve(prof.broken_frac, 1.0, pal.brokenEdge);
  }

  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = padL + (state.hoverBin / Math.max(1, bins - 1)) * gw;
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, padT);
    ctx.lineTo(hx, padT + gh);
    ctx.stroke();
  }
  ctx.fillStyle = pal.muted;
  ctx.font = '11px ui-monospace, monospace';
  ctx.fillText('Soma (0 um)', padL, cv.height - 4);
  ctx.textAlign = 'right';
  ctx.fillText('NMJ (' + fix(g.length_um || 2000, 0) + ' um)', padL + gw, cv.height - 4);
  ctx.textAlign = 'left';
}

function drawSeries(id, series, color, pinned) {
  const cv = $(id);
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 360;
  cv.height = 110;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(0, cv.height - 1);
  ctx.lineTo(cv.width, cv.height - 1);
  ctx.stroke();
  if (series.length < 2) {
    ctx.fillStyle = pal.muted;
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
    ctx.strokeStyle = pal.pin;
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

export function renderCharts() {
  const pal = canvasPalette();
  const pin = state.pinnedSeries;
  drawSeries('chart-atp', state.series.atp, pal.atpLine, pin ? pin.atp : null);
  drawSeries('chart-int', state.series.integrity, pal.intLine, pin ? pin.integrity : null);
  drawSeries('chart-jam', state.series.jam, pal.jamLine, pin ? pin.jam : null);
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

export async function refreshHistory() {
  try {
    const hist = await getJSON('/api/history?limit=1200');
    if (hist && Array.isArray(hist.samples)) applyHistory(hist.samples);
  } catch (e) {
    /* keep the current chart series */
  }
}

export function updateScrubber() {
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

export function renderAll() {
  const f = currentFrame();
  renderAxon(f);
  renderSpatialProfile(f);
  renderKymo();
  renderCharts();
  updateScrubber();
}

export async function loadInitial() {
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
    hooks.updateThresholdLabels();
    setStatus('live-state', '', null);
    renderAll();
  } catch (e) {
    setStatus('live-state', 'Live data unavailable: ' + e.message, 'error');
  }
}

export function connectStream() {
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

export async function control(action, extra) {
  try {
    const body = Object.assign({ action: action }, extra || {});
    const st = await postJSON('/api/control', body);
    applyStatus(st.status);
    setStatus('live-state', '', null);
  } catch (e) {
    setStatus('live-state', 'Control failed: ' + e.message, 'error');
  }
}

export function initControls() {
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

export function initQuickControls() {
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
        if (await hooks.applyParams(patch, 'live-state', 'Live parameters updated.')) {
          Object.assign(state.values, patch);
          hooks.buildParams();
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

export function initSpatialInspect() {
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

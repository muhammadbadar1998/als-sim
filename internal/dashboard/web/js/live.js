import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';
import { canvasPalette } from './theme.js';

const IS_LE = new Uint32Array(new Uint8Array([1, 0, 0, 0]).buffer)[0] === 1;
const AXON_PAD = { l: 30, r: 10, t: 6, b: 22 };
const KYMO_PAD = { l: 46, r: 10, t: 8, b: 22 };
const PROF_PAD = { l: 46, r: 10, t: 12, b: 22 };
const CHART_PAD = { l: 44, r: 10, t: 16, b: 20 };

let axonBufCanvas = null;
let axonBufCtx = null;
let axonImg = null;
let kymoBufCanvas = null;
let kymoBufCtx = null;
let kymoImg = null;
let hoverKymoRow = -1;

const dirty = { axon: false, kymo: false, profile: false, charts: false, scrub: false };
let rafId = 0;

function packRGB(r, g, b) {
  return IS_LE
    ? ((255 << 24) | ((b & 255) << 16) | ((g & 255) << 8) | (r & 255)) >>> 0
    : (((r & 255) << 24) | ((g & 255) << 16) | ((b & 255) << 8) | 255) >>> 0;
}

function hexToRGB32(hex) {
  const n = parseInt(hex.slice(1), 16);
  return packRGB((n >> 16) & 255, (n >> 8) & 255, n & 255);
}

const CODE_COLORS = [null, '#46c99a', '#56b4e9', '#cc79a7', '#e69f00', '#ff5a3c'];
const CODE_RGB32 = CODE_COLORS.map((c) => (c ? hexToRGB32(c) : 0));

function scheduleRender(flags) {
  if (flags.axon) dirty.axon = true;
  if (flags.kymo) dirty.kymo = true;
  if (flags.profile) dirty.profile = true;
  if (flags.charts) dirty.charts = true;
  if (flags.scrub) dirty.scrub = true;
  if (rafId) return;
  rafId = requestAnimationFrame(() => {
    rafId = 0;
    const f = currentFrame();
    const doAxon = dirty.axon;
    const doKymo = dirty.kymo;
    const doProfile = dirty.profile;
    const doCharts = dirty.charts;
    const doScrub = dirty.scrub;
    dirty.axon = dirty.kymo = dirty.profile = dirty.charts = dirty.scrub = false;
    if (doAxon) renderAxon(f);
    if (doProfile) renderSpatialProfile(f);
    if (doKymo) renderKymo();
    if (doCharts) renderCharts();
    if (doScrub) updateScrubber();
  });
}

export function setConn(text, ok) {
  const el = $('conn');
  if (!el) return;
  el.textContent = text;
  el.classList.toggle('is-ok', !!ok);
  el.classList.toggle('is-error', !ok);
}

function updateSpeedUI(speed) {
  setText($('speed-label'), fix(speed, 1) + 'x');
  document.querySelectorAll('[data-speed]').forEach((btn) => {
    const v = Number(btn.dataset.speed);
    const match = Math.abs(v - Number(speed)) < 0.05;
    btn.setAttribute('aria-pressed', match ? 'true' : 'false');
  });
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
  const coachPlay = $('coach-play');
  if (coachPlay) coachPlay.textContent = s.playing ? 'Pause' : 'Play';
  const seed = $('seed');
  if (seed && document.activeElement !== seed) seed.value = String(s.seed);
  const speed = $('speed');
  if (speed && document.activeElement !== speed) speed.value = String(s.speed);
  updateSpeedUI(s.speed);
}

function pushHistory(t) {
  state.history.push(t);
  if (state.history.length > 1200) state.history.shift();
  state.series.atp.push(Number(t.distal_atp) || 0);
  state.series.integrity.push(Number(t.mean_track_integrity) || 0);
  state.series.jam.push(Number(t.jam_density) || 0);
  if (state.series.atp.length > 1200) state.series.atp.shift();
  if (state.series.integrity.length > 1200) state.series.integrity.shift();
  if (state.series.jam.length > 1200) state.series.jam.shift();
}

function updateBreakdown(t) {
  const anchored = Math.max(0, Number(t.stationary_fraction) || 0);
  const motile = Math.max(0, Number(t.motile_fraction) || 0);
  const detached = Math.max(0, Number(t.detached_fraction) || 0);
  const demand = Math.max(0, Number(t.demand_fraction) || 0);
  let jammed = Math.max(0, 1 - anchored - motile - detached - demand);
  if (t.motile_fraction == null && t.detached_fraction == null) {
    jammed = 0;
  }
  const setW = (id, frac) => {
    const el = $(id);
    if (el) el.style.width = (Math.min(1, Math.max(0, frac)) * 100).toFixed(1) + '%';
  };
  setW('cb-motile', motile);
  setW('cb-anchored', anchored);
  setW('cb-jammed', jammed);
  setW('cb-detached', detached);
  setW('cb-demand', demand);
  setText(
    $('cargo-breakdown-text'),
    'Motile ' + fix(motile * 100, 1) + '% | Anchored (SNPH) ' + fix(anchored * 100, 1) +
    '% | Jammed ' + fix(jammed * 100, 1) + '% | Detached ' + fix(detached * 100, 1) +
    '% | Demand ' + fix(demand * 100, 1) + '%'
  );
}

function renderTelemetryReadouts(t) {
  if (!t) return;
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
  setText($('stat-mitophagy'), String(t.mitophagy_cleared || 0));
  setText($('stat-count'), String(t.mito_count || 0));
  setSurvival(t);
  updateBreakdown(t);
}

export function applyTelemetry(t) {
  if (!t) return;
  state.telemetry = t;
  const lastHist = state.history[state.history.length - 1];
  if (!lastHist || Number(t.step) > Number(lastHist.step)) {
    pushHistory(t);
  }
  if (state.follow) {
    renderTelemetryReadouts(t);
  }
}

export function setSurvival(t) {
  const card = $('survival');
  const text = $('survival-text');
  const label = $('survival-label');
  if (!card || !text) return;
  const atp = Number(t.distal_atp) || 0;
  const nmj = Number(t.nmj_health);
  const hasNmj = Number.isFinite(nmj);
  const atpOK = atp >= state.threshold;
  const nmjOK = !hasNmj || nmj >= 0.5;
  card.classList.remove('is-ok', 'is-warn', 'is-error');
  if (!atpOK) {
    text.textContent = 'Starving ' + fix(atp, 2);
    card.classList.add('is-error');
  } else if (!nmjOK) {
    text.textContent = 'Survives ' + fix(atp, 2) + ' (NMJ ' + fix(nmj, 2) + ' < 0.50)';
    card.classList.add('is-warn');
  } else {
    text.textContent = 'Survives ' + fix(atp, 2);
    card.classList.add('is-ok');
  }
  if (label) label.textContent = 'NMJ status, threshold ' + fix(state.threshold, 2);
}

function currentFrame() {
  if (state.kymo.length === 0) return null;
  const idx = Math.min(Math.max(0, state.scrub), state.kymo.length - 1);
  return state.kymo[idx];
}

function telemetryForStep(step) {
  const h = state.history;
  if (!h || h.length === 0) return null;
  let lo = 0;
  let hi = h.length - 1;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (Number(h[mid].step) < step) lo = mid + 1;
    else hi = mid;
  }
  if (lo > 0 && Math.abs(Number(h[lo - 1].step) - step) < Math.abs(Number(h[lo].step) - step)) {
    return h[lo - 1];
  }
  return h[lo];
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
  }
  scheduleRender({ axon: state.follow, profile: state.follow, kymo: true, scrub: true, charts: !state.follow });
}

function replaceKymo(frames) {
  if (!Array.isArray(frames)) return;
  state.kymo = frames.map(normalizeFrame).filter(Boolean);
  state.follow = true;
  state.scrub = state.kymo.length ? state.kymo.length - 1 : 0;
  renderAll();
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
  state.history = [];
  state.series = { atp: [], integrity: [], jam: [] };
  state.follow = true;
  state.scrub = 0;
  state.lastStep = 0;
  state.hoverBin = -1;
  state.hoverLane = -1;
  state.chartHoverIdx = -1;
  hoverKymoRow = -1;
  renderAll();
  setText($('scrub-label'), 'following live');
  const liveBtn = $('btn-scrub-live');
  if (liveBtn) liveBtn.hidden = true;
}

export function renderAxon(frame) {
  const cv = $('axon');
  if (!cv) return;
  const pal = canvasPalette();
  const g = state.geometry || {};
  const lanes = Math.max(1, g.lanes || 1);
  const bins = Math.max(1, g.bins || 1);
  const lengthUM = Number(g.length_um) || 2000;
  cv.width = 1000;
  cv.height = Math.max(120, lanes * 20 + AXON_PAD.t + AXON_PAD.b);
  const ctx = cv.getContext('2d');
  if (!ctx) return;

  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  const gw = cv.width - AXON_PAD.l - AXON_PAD.r;
  const gh = cv.height - AXON_PAD.t - AXON_PAD.b;

  if (frame) {
    if (!axonBufCanvas) {
      axonBufCanvas = document.createElement('canvas');
      axonBufCtx = axonBufCanvas.getContext('2d');
    }
    if (axonBufCanvas.width !== bins || axonBufCanvas.height !== lanes || !axonImg) {
      axonBufCanvas.width = bins;
      axonBufCanvas.height = lanes;
      axonImg = axonBufCtx.createImageData(bins, lanes);
    }
    const px = new Uint32Array(axonImg.data.buffer);
    const brokenRGB = pal.light ? packRGB(239, 68, 68) : packRGB(185, 28, 48);
    const tracks = frame.tracks || [];
    const codes = frame.codes || [];

    for (let lane = 0; lane < lanes; lane++) {
      const rowOff = lane * bins;
      for (let bin = 0; bin < bins; bin++) {
        const idx = rowOff + bin;
        const code = codes[idx] || 0;
        if (code && CODE_RGB32[code]) {
          px[idx] = CODE_RGB32[code];
        } else {
          const tr = tracks[idx] || 0;
          if (tr === 0 && tracks.length > idx) {
            px[idx] = brokenRGB;
          } else {
            const frac = tr / 255;
            if (pal.light) {
              const v = Math.round(196 + frac * 44);
              px[idx] = packRGB(v, v + 4, v + 9);
            } else {
              const v = Math.round(20 + frac * 44);
              px[idx] = packRGB(v, v + 5, v + 11);
            }
          }
        }
      }
    }
    axonBufCtx.putImageData(axonImg, 0, 0);
    ctx.save();
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(axonBufCanvas, AXON_PAD.l, AXON_PAD.t, gw, gh);
    ctx.restore();

    // Subtle lane dividers for readability across 8 lanes
    ctx.strokeStyle = pal.light ? 'rgba(15,23,42,0.12)' : 'rgba(255,255,255,0.06)';
    ctx.lineWidth = 1;
    const ch = gh / lanes;
    for (let l = 1; l < lanes; l++) {
      const ly = Math.round(AXON_PAD.t + l * ch) + 0.5;
      ctx.beginPath();
      ctx.moveTo(AXON_PAD.l, ly);
      ctx.lineTo(AXON_PAD.l + gw, ly);
      ctx.stroke();
    }
  }

  // Lane labels on left & distance ticks along bottom
  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textBaseline = 'middle';
  ctx.textAlign = 'right';
  const ch = gh / lanes;
  for (let l = 0; l < lanes; l++) {
    ctx.fillText('L' + l, AXON_PAD.l - 5, AXON_PAD.t + (l + 0.5) * ch);
  }
  ctx.textBaseline = 'alphabetic';
  for (let i = 0; i <= 4; i++) {
    const frac = i / 4;
    const tx = AXON_PAD.l + frac * gw;
    ctx.textAlign = i === 0 ? 'left' : (i === 4 ? 'right' : 'center');
    ctx.fillText(Math.round(frac * lengthUM) + (i === 4 ? ' um' : ''), tx, cv.height - 5);
  }
  ctx.textAlign = 'left';

  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = AXON_PAD.l + ((state.hoverBin + 0.5) / bins) * gw;
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.moveTo(hx, AXON_PAD.t);
    ctx.lineTo(hx, AXON_PAD.t + gh);
    ctx.stroke();
  }
  const microPanel = $('microscope-panel');
  if (microPanel && microPanel.open) {
    const x0 = AXON_PAD.l + ((state.microPos || 0) / lengthUM) * gw;
    const x1 = AXON_PAD.l + (Math.min(lengthUM, (state.microPos || 0) + (state.microSpan || 200)) / lengthUM) * gw;
    ctx.strokeStyle = pal.light ? '#0f172a' : '#f8fafc';
    ctx.lineWidth = 2;
    ctx.strokeRect(x0, AXON_PAD.t + 1, Math.max(4, x1 - x0), gh - 2);
  }
}

export function renderKymo() {
  const cv = $('kymo');
  if (!cv) return;
  const pal = canvasPalette();
  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const lanes = Math.max(1, g.lanes || 1);
  const lengthUM = Number(g.length_um) || 2000;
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
  const gw = cv.width - KYMO_PAD.l - KYMO_PAD.r;
  const gh = cv.height - KYMO_PAD.t - KYMO_PAD.b;

  if (!kymoBufCanvas) {
    kymoBufCanvas = document.createElement('canvas');
    kymoBufCtx = kymoBufCanvas.getContext('2d');
  }
  if (kymoBufCanvas.width !== bins || kymoBufCanvas.height !== rows || !kymoImg) {
    kymoBufCanvas.width = bins;
    kymoBufCanvas.height = rows;
    kymoImg = kymoBufCtx.createImageData(bins, rows);
  }
  const px = new Uint32Array(kymoImg.data.buffer);
  const bgRGBA = hexToRGB32(pal.bg);
  px.fill(bgRGBA);

  for (let r = 0; r < rows; r++) {
    const f = frames[start + r];
    const codes = f.codes || [];
    const rowOff = r * bins;
    for (let bin = 0; bin < bins; bin++) {
      let code = 0;
      for (let lane = 0; lane < lanes; lane++) {
        const c = codes[lane * bins + bin] || 0;
        if (c > code) code = c;
      }
      if (code && CODE_RGB32[code]) {
        px[rowOff + bin] = CODE_RGB32[code];
      }
    }
  }
  kymoBufCtx.putImageData(kymoImg, 0, 0);
  ctx.save();
  ctx.imageSmoothingEnabled = false;
  ctx.drawImage(kymoBufCanvas, KYMO_PAD.l, KYMO_PAD.t, gw, gh);
  ctx.restore();

  // Axes & labels
  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.strokeRect(KYMO_PAD.l + 0.5, KYMO_PAD.t + 0.5, gw - 1, gh - 1);

  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'right';
  ctx.fillText(fix(frames[start].time, 1) + 's', KYMO_PAD.l - 5, KYMO_PAD.t + 10);
  ctx.fillText(fix(frames[n - 1].time, 1) + 's', KYMO_PAD.l - 5, KYMO_PAD.t + gh - 2);

  for (let i = 0; i <= 4; i++) {
    const frac = i / 4;
    const tx = KYMO_PAD.l + frac * gw;
    ctx.textAlign = i === 0 ? 'left' : (i === 4 ? 'right' : 'center');
    ctx.fillText(Math.round(frac * lengthUM) + (i === 4 ? ' um' : ''), tx, cv.height - 5);
  }
  ctx.textAlign = 'left';

  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = KYMO_PAD.l + ((state.hoverBin + 0.5) / bins) * gw;
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, KYMO_PAD.t);
    ctx.lineTo(hx, KYMO_PAD.t + gh);
    ctx.stroke();
  }

  if (!state.follow && state.scrub >= start && state.scrub < n) {
    const sy = KYMO_PAD.t + ((state.scrub - start + 0.5) / rows) * gh;
    ctx.save();
    ctx.setLineDash([4, 3]);
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.moveTo(KYMO_PAD.l, sy);
    ctx.lineTo(KYMO_PAD.l + gw, sy);
    ctx.stroke();
    ctx.restore();
  }
}

export function renderSpatialProfile(frame) {
  const cv = $('spatial-profile');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 160;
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
  const gw = cv.width - PROF_PAD.l - PROF_PAD.r;
  const gh = cv.height - PROF_PAD.t - PROF_PAD.b;
  const useLog = !!state.profLog;
  const txVal = (v) => (useLog ? Math.log10(1 + Math.max(0, Number(v) || 0)) : Math.max(0, Number(v) || 0));

  const drawCurve = (arr, maxVal, color, mapFn) => {
    if (!arr || arr.length < 2) return;
    const denom = maxVal > 0 ? maxVal : 1;
    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.beginPath();
    for (let i = 0; i < arr.length; i++) {
      const x = PROF_PAD.l + (i / (arr.length - 1)) * gw;
      const val = mapFn ? mapFn(arr[i]) : Math.max(0, Number(arr[i]) || 0);
      const frac = Math.min(1, Math.max(0, val / denom));
      const y = PROF_PAD.t + gh - frac * gh;
      if (i === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    }
    ctx.stroke();
  };

  let rawMaxATP = Math.max(state.threshold * 1.4, 3);
  for (let i = 0; i < n; i++) {
    if (prof.atp[i] > rawMaxATP) rawMaxATP = prof.atp[i];
  }
  const maxATP = useLog ? txVal(rawMaxATP) : rawMaxATP;

  let rawMaxPcr = 5;
  if (prof.pcr) {
    for (let i = 0; i < prof.pcr.length; i++) {
      if (prof.pcr[i] > rawMaxPcr) rawMaxPcr = prof.pcr[i];
    }
  }
  const maxPcr = useLog ? txVal(rawMaxPcr) : rawMaxPcr;

  let maxSt = 0.25;
  if (prof.stress) {
    for (let i = 0; i < prof.stress.length; i++) {
      if (prof.stress[i] > maxSt) maxSt = prof.stress[i];
    }
  }

  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(PROF_PAD.l, PROF_PAD.t);
  ctx.lineTo(PROF_PAD.l, PROF_PAD.t + gh);
  ctx.lineTo(PROF_PAD.l + gw, PROF_PAD.t + gh);
  ctx.stroke();

  if (state.profileLayers.atp) {
    const thV = useLog ? txVal(state.threshold) : state.threshold;
    const thY = PROF_PAD.t + gh - Math.min(1, thV / (maxATP || 1)) * gh;
    ctx.save();
    ctx.setLineDash([4, 4]);
    ctx.strokeStyle = pal.guide;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(PROF_PAD.l, thY);
    ctx.lineTo(PROF_PAD.l + gw, thY);
    ctx.stroke();
    ctx.fillStyle = pal.muted;
    ctx.font = '10px ui-monospace, monospace';
    ctx.fillText('thr ' + fix(state.threshold, 2), PROF_PAD.l + 4, Math.max(PROF_PAD.t + 10, thY - 3));
    ctx.restore();
    drawCurve(prof.atp, maxATP, pal.atpLine, txVal);
  }
  if (state.profileLayers.pcr && prof.pcr) {
    drawCurve(prof.pcr, maxPcr, '#0284c7', txVal);
  }
  if (state.profileLayers.stress && prof.stress) {
    drawCurve(prof.stress, maxSt, pal.jamLine, null);
  }
  if (state.profileLayers.broken && prof.broken_frac) {
    drawCurve(prof.broken_frac, 1.0, pal.brokenEdge, null);
  }
  if (state.profileLayers.ca && prof.ca) {
    let maxCa = 1.0;
    for (let i = 0; i < prof.ca.length; i++) if (prof.ca[i] > maxCa) maxCa = prof.ca[i];
    drawCurve(prof.ca, maxCa, '#38bdf8', null);
  }
  if (state.profileLayers.ros && prof.ros) {
    let maxRos = 0.5;
    for (let i = 0; i < prof.ros.length; i++) if (prof.ros[i] > maxRos) maxRos = prof.ros[i];
    drawCurve(prof.ros, maxRos, '#f43f5e', null);
  }

  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const lengthUM = Number(g.length_um) || 2000;
  if (state.hoverBin >= 0 && state.hoverBin < bins) {
    const hx = PROF_PAD.l + (state.hoverBin / Math.max(1, bins - 1)) * gw;
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, PROF_PAD.t);
    ctx.lineTo(hx, PROF_PAD.t + gh);
    ctx.stroke();
  }

  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'right';
  ctx.fillText(fix(rawMaxATP, 1), PROF_PAD.l - 5, PROF_PAD.t + 10);
  ctx.fillText('0', PROF_PAD.l - 5, PROF_PAD.t + gh);
  for (let i = 0; i <= 4; i++) {
    const frac = i / 4;
    const tx = PROF_PAD.l + frac * gw;
    ctx.textAlign = i === 0 ? 'left' : (i === 4 ? 'right' : 'center');
    ctx.fillText(Math.round(frac * lengthUM) + (i === 4 ? ' um' : ''), tx, cv.height - 5);
  }
  ctx.textAlign = 'right';
  ctx.fillText((useLog ? 'log10(1+x) ' : '') + 'ATP max ' + fix(rawMaxATP, 1) + ' mM | Stress max ' + fix(maxSt, 2), PROF_PAD.l + gw, PROF_PAD.t + 10);
  ctx.textAlign = 'left';
}

function drawSeries(id, series, color, pinned, opts) {
  const cv = $(id);
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 380;
  cv.height = 135;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);

  const gw = cv.width - CHART_PAD.l - CHART_PAD.r;
  const gh = cv.height - CHART_PAD.t - CHART_PAD.b;
  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(CHART_PAD.l, CHART_PAD.t);
  ctx.lineTo(CHART_PAD.l, CHART_PAD.t + gh);
  ctx.lineTo(CHART_PAD.l + gw, CHART_PAD.t + gh);
  ctx.stroke();

  if (series.length < 2) {
    ctx.fillStyle = pal.muted;
    ctx.font = '12px system-ui, sans-serif';
    ctx.fillText('waiting for samples', CHART_PAD.l + 8, CHART_PAD.t + 22);
    return;
  }

  let minV = opts.zeroBase ? 0 : Infinity;
  let maxV = opts.zeroBase ? 0 : -Infinity;
  for (let i = 0; i < series.length; i++) {
    if (series[i] < minV) minV = series[i];
    if (series[i] > maxV) maxV = series[i];
  }
  if (Array.isArray(pinned)) {
    for (let i = 0; i < pinned.length; i++) {
      if (pinned[i] < minV) minV = pinned[i];
      if (pinned[i] > maxV) maxV = pinned[i];
    }
  }
  if (opts.threshold != null) {
    if (opts.threshold > maxV) maxV = opts.threshold * 1.15;
    if (opts.threshold < minV) minV = opts.threshold * 0.85;
  }
  if (!Number.isFinite(minV)) minV = 0;
  if (!Number.isFinite(maxV) || maxV <= minV) maxV = minV + 1;
  if (!opts.zeroBase) {
    const pad = Math.max(0.02, (maxV - minV) * 0.15);
    minV = Math.max(0, minV - pad);
    maxV = Math.min(1, maxV + pad);
  }
  const span = maxV - minV || 1;
  const yOf = (v) => CHART_PAD.t + gh - Math.min(1, Math.max(0, (v - minV) / span)) * gh;

  if (opts.threshold != null && opts.threshold >= minV && opts.threshold <= maxV) {
    const ty = yOf(opts.threshold);
    ctx.save();
    ctx.setLineDash([4, 4]);
    ctx.strokeStyle = pal.guide;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(CHART_PAD.l, ty);
    ctx.lineTo(CHART_PAD.l + gw, ty);
    ctx.stroke();
    ctx.fillStyle = pal.muted;
    ctx.font = '10px ui-monospace, monospace';
    ctx.fillText('thr ' + fix(opts.threshold, 2), CHART_PAD.l + 4, Math.max(CHART_PAD.t + 9, ty - 3));
    ctx.restore();
  }

  if (Array.isArray(pinned) && pinned.length >= 2) {
    ctx.save();
    ctx.setLineDash([4, 4]);
    ctx.strokeStyle = pal.pin;
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    for (let i = 0; i < pinned.length; i++) {
      const x = CHART_PAD.l + (i / (pinned.length - 1)) * gw;
      const y = yOf(pinned[i]);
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
    const x = CHART_PAD.l + (i / (series.length - 1)) * gw;
    const y = yOf(series[i]);
    if (i === 0) ctx.moveTo(x, y);
    else ctx.lineTo(x, y);
  }
  ctx.stroke();

  // Scrub cursor when inspecting historical frame
  if (!state.follow && state.history.length === series.length) {
    const f = currentFrame();
    const sTel = f ? telemetryForStep(f.step) : null;
    if (sTel) {
      const sIdx = state.history.indexOf(sTel);
      if (sIdx >= 0) {
        const cx = CHART_PAD.l + (sIdx / (series.length - 1)) * gw;
        ctx.save();
        ctx.setLineDash([3, 3]);
        ctx.strokeStyle = pal.crosshair;
        ctx.lineWidth = 1.2;
        ctx.beginPath();
        ctx.moveTo(cx, CHART_PAD.t);
        ctx.lineTo(cx, CHART_PAD.t + gh);
        ctx.stroke();
        ctx.restore();
      }
    }
  }

  // Event markers from Laser Sever, Tetanic Burst, or live Drug Dosing.
  if (state.markers && state.markers.length > 0 && state.history.length >= 2) {
    const t0 = Number(state.history[0].time) || 0;
    const t1 = Number(state.history[state.history.length - 1].time) || 0;
    const tSpan = t1 - t0;
    if (tSpan > 0) {
      for (const mk of state.markers) {
        const mt = Number(mk.time);
        if (mt < t0 || mt > t1) continue;
        const mx = CHART_PAD.l + ((mt - t0) / tSpan) * gw;
        ctx.save();
        ctx.setLineDash([2, 2]);
        ctx.strokeStyle = mk.kind === 'laser' ? '#ff3b5c' : (mk.kind === 'tetanus' ? '#38bdf8' : '#e69f00');
        ctx.lineWidth = 1.5;
        ctx.beginPath();
        ctx.moveTo(mx, CHART_PAD.t);
        ctx.lineTo(mx, CHART_PAD.t + gh);
        ctx.stroke();
        ctx.restore();
      }
    }
  }

  // Hover indicator
  if (state.chartHoverIdx >= 0 && state.chartHoverIdx < series.length) {
    const hi = state.chartHoverIdx;
    const hx = CHART_PAD.l + (hi / (series.length - 1)) * gw;
    const hy = yOf(series[hi]);
    ctx.strokeStyle = pal.crosshair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(hx, CHART_PAD.t);
    ctx.lineTo(hx, CHART_PAD.t + gh);
    ctx.stroke();
    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.arc(hx, hy, 3.5, 0, Math.PI * 2);
    ctx.fill();
  }

  // Axis labels & optional pinned legend
  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'right';
  ctx.fillText(fix(maxV, opts.decimals), CHART_PAD.l - 5, CHART_PAD.t + 9);
  ctx.fillText(fix(minV, opts.decimals), CHART_PAD.l - 5, CHART_PAD.t + gh);
  if (state.history.length >= 2) {
    const t0 = Number(state.history[0].time) || 0;
    const t1 = Number(state.history[state.history.length - 1].time) || 0;
    ctx.textAlign = 'left';
    ctx.fillText(fix(t0, 1) + 's', CHART_PAD.l, cv.height - 5);
    ctx.textAlign = 'right';
    ctx.fillText(fix(t1, 1) + 's', CHART_PAD.l + gw, cv.height - 5);
  }
  if (Array.isArray(pinned) && pinned.length >= 2) {
    ctx.textAlign = 'right';
    ctx.fillStyle = pal.muted;
    ctx.fillText('solid: live | dashed: pinned', CHART_PAD.l + gw, CHART_PAD.t + 9);
  }
  ctx.textAlign = 'left';
}

export function renderCharts() {
  const pal = canvasPalette();
  const pin = state.pinnedSeries;
  drawSeries('chart-atp', state.series.atp, pal.atpLine, pin ? pin.atp : null, { zeroBase: true, decimals: 1, threshold: state.threshold });
  drawSeries('chart-int', state.series.integrity, pal.intLine, pin ? pin.integrity : null, { zeroBase: false, decimals: 3 });
  drawSeries('chart-jam', state.series.jam, pal.jamLine, pin ? pin.jam : null, { zeroBase: true, decimals: 3 });
}

function applyHistory(samples) {
  if (!Array.isArray(samples)) return;
  state.history = [];
  state.series = { atp: [], integrity: [], jam: [] };
  for (const t of samples) {
    pushHistory(t);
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
  if (!f) {
    setText($('scrub-label'), 'no frames');
  } else if (state.follow) {
    setText($('scrub-label'), 'following live (t ' + fix(f.time, 2) + ' s)');
  } else {
    setText($('scrub-label'), 'inspecting t ' + fix(f.time, 2) + ' s (frame ' + (state.scrub + 1) + '/' + state.kymo.length + ')');
  }
  const liveBtn = $('btn-scrub-live');
  if (liveBtn) liveBtn.hidden = state.follow || state.kymo.length < 2;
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
    if (params && params.values) {
      state.values = params.values;
      if (Number.isFinite(Number(params.values.nmj_survival_threshold))) {
        state.threshold = Number(params.values.nmj_survival_threshold);
      }
      hooks.syncQuickControls();
    }
    if (st.markers && Array.isArray(st.markers)) state.markers = st.markers;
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
      const st = JSON.parse(ev.data);
      applyStatus(st);
      const cur = ($('live-state') && $('live-state').textContent) || '';
      if (!st.playing && Number(st.step) === 0 && (!cur || cur.startsWith('Loading') || cur.startsWith('Paused at t = 0'))) {
        setStatus('live-state', 'Paused at t = 0.00 s. Press Play (Space) or pick a preset to begin.', null);
      } else if (st.playing && cur.startsWith('Paused at t = 0')) {
        setStatus('live-state', '', null);
      }
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.addEventListener('telemetry', (ev) => {
    try {
      applyTelemetry(JSON.parse(ev.data));
      scheduleRender({ charts: true });
      hooks.refreshMicroscope(false);
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.addEventListener('marker', (ev) => {
    try {
      const m = JSON.parse(ev.data);
      state.markers.push(m);
      if (state.markers.length > 64) state.markers.shift();
      scheduleRender({ charts: true });
    } catch (e) {
      /* ignore malformed frame */
    }
  });
  es.addEventListener('twin', (ev) => {
    try {
      hooks.applyTwinState(JSON.parse(ev.data));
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
    if (st.markers && Array.isArray(st.markers)) state.markers = st.markers;
    applyStatus(st.status);
    if (st.telemetry && state.follow) renderTelemetryReadouts(st.telemetry);
    setStatus('live-state', '', null);
  } catch (e) {
    setStatus('live-state', 'Control failed: ' + e.message, 'error');
  }
}

function scrubToIndex(idx) {
  state.scrub = idx;
  state.follow = idx >= state.kymo.length - 1;
  const f = currentFrame();
  if (f) {
    renderAxon(f);
    renderSpatialProfile(f);
    renderKymo();
    if (!state.follow) {
      const hTel = telemetryForStep(f.step);
      if (hTel) renderTelemetryReadouts(hTel);
    } else if (state.telemetry) {
      renderTelemetryReadouts(state.telemetry);
    }
    renderCharts();
  }
  updateScrubber();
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
    updateSpeedUI(parseFloat($('speed').value));
  });
  $('speed').addEventListener('change', () => {
    control('speed', { speed: parseFloat($('speed').value) });
  });
  document.querySelectorAll('[data-speed]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const v = Number(btn.dataset.speed);
      if (!Number.isFinite(v)) return;
      $('speed').value = String(v);
      updateSpeedUI(v);
      control('speed', { speed: v });
    });
  });
  const jumpDemo = $('btn-jump-demo');
  if (jumpDemo) {
    jumpDemo.addEventListener('click', () => {
      const target = $('demo-section');
      if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
  }
  $('scrub').addEventListener('input', () => {
    scrubToIndex(parseInt($('scrub').value, 10) || 0);
  });
  const followBtn = $('btn-scrub-live');
  if (followBtn) {
    followBtn.addEventListener('click', () => {
      if (state.kymo.length > 0) scrubToIndex(state.kymo.length - 1);
    });
  }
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
  const f = currentFrame();
  const g = state.geometry || {};
  const bins = Math.max(1, g.bins || 1);
  const binUM = Number(g.bin_um) || 5;
  if (!f || state.hoverBin < 0 || state.hoverBin >= bins) {
    setText($('axon-inspect'), 'Hover axon, kymograph, or spatial profile to inspect local fields.');
    setText($('profile-inspect'), 'Hover profile to inspect local ATP, PCr, stress, and broken tracks.');
    setText($('kymo-inspect'), 'Hover kymograph to inspect spatial position and time.');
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
    const line = 'x ' + fix(xUM, 0) + ' um | ' + laneTxt + 'ATP ' + fix(atp, 2) + ' mM | PCr ' + fix(pcr, 2) + ' mM | stress ' + fix(st, 3) + ' | broken ' + fix(br * 100, 0) + '%';
    setText($('axon-inspect'), line);
    setText($('profile-inspect'), 'x ' + fix(xUM, 0) + ' um | ATP ' + fix(atp, 2) + ' mM | PCr ' + fix(pcr, 2) + ' mM | stress ' + fix(st, 3) + ' | broken ' + fix(br * 100, 0) + '%');
  } else {
    setText($('axon-inspect'), 'x ' + fix(xUM, 0) + ' um');
    setText($('profile-inspect'), 'x ' + fix(xUM, 0) + ' um');
  }
  if (hoverKymoRow >= 0 && state.kymo.length > 0) {
    const rows = Math.min(state.kymo.length, 360);
    const start = state.kymo.length - rows;
    const kf = state.kymo[Math.min(state.kymo.length - 1, start + hoverKymoRow)];
    setText($('kymo-inspect'), 'x ' + fix(xUM, 0) + ' um | t ' + fix(kf.time, 2) + ' s (step ' + kf.step + ')');
  } else {
    setText($('kymo-inspect'), 'x ' + fix(xUM, 0) + ' um');
  }
}

export function initSpatialInspect() {
  const axon = $('axon');
  const kymo = $('kymo');
  const prof = $('spatial-profile');
  const mapBin = (ev, pad) => {
    const cv = ev.currentTarget;
    const rect = cv.getBoundingClientRect();
    if (!rect.width) return -1;
    const g = state.geometry || {};
    const bins = Math.max(1, g.bins || 1);
    const xCanvas = ((ev.clientX - rect.left) / rect.width) * cv.width;
    const gw = cv.width - pad.l - pad.r;
    const rx = Math.min(1, Math.max(0, (xCanvas - pad.l) / Math.max(1, gw)));
    return Math.min(bins - 1, Math.floor(rx * bins));
  };

  const onMove = (ev, kind) => {
    const pad = kind === 'axon' ? AXON_PAD : (kind === 'kymo' ? KYMO_PAD : PROF_PAD);
    state.hoverBin = mapBin(ev, pad);
    const cv = ev.currentTarget;
    const rect = cv.getBoundingClientRect();
    if (kind === 'axon' && rect.height) {
      const g = state.geometry || {};
      const lanes = Math.max(1, g.lanes || 1);
      const yCanvas = ((ev.clientY - rect.top) / rect.height) * cv.height;
      const gh = cv.height - AXON_PAD.t - AXON_PAD.b;
      const ry = Math.min(1, Math.max(0, (yCanvas - AXON_PAD.t) / Math.max(1, gh)));
      state.hoverLane = Math.min(lanes - 1, Math.floor(ry * lanes));
      hoverKymoRow = -1;
    } else if (kind === 'kymo' && rect.height && state.kymo.length > 0) {
      const rows = Math.min(state.kymo.length, 360);
      const yCanvas = ((ev.clientY - rect.top) / rect.height) * cv.height;
      const gh = cv.height - KYMO_PAD.t - KYMO_PAD.b;
      const ry = Math.min(1, Math.max(0, (yCanvas - KYMO_PAD.t) / Math.max(1, gh)));
      hoverKymoRow = Math.min(rows - 1, Math.floor(ry * rows));
      state.hoverLane = -1;
    } else {
      state.hoverLane = -1;
      hoverKymoRow = -1;
    }
    scheduleRender({ axon: true, kymo: true, profile: true });
    updateAxonInspect();
  };

  const onLeave = () => {
    state.hoverBin = -1;
    state.hoverLane = -1;
    hoverKymoRow = -1;
    scheduleRender({ axon: true, kymo: true, profile: true });
    updateAxonInspect();
  };

  if (axon) {
    axon.addEventListener('mousemove', (ev) => onMove(ev, 'axon'));
    axon.addEventListener('mouseleave', onLeave);
  }
  if (kymo) {
    kymo.addEventListener('mousemove', (ev) => onMove(ev, 'kymo'));
    kymo.addEventListener('mouseleave', onLeave);
  }
  if (prof) {
    prof.addEventListener('mousemove', (ev) => onMove(ev, 'profile'));
    prof.addEventListener('mouseleave', onLeave);
  }

  ['chart-atp', 'chart-int', 'chart-jam'].forEach((id) => {
    const cv = $(id);
    if (!cv) return;
    cv.addEventListener('mousemove', (ev) => {
      const n = state.series.atp.length;
      if (n < 2) return;
      const rect = cv.getBoundingClientRect();
      const xCanvas = ((ev.clientX - rect.left) / rect.width) * cv.width;
      const gw = cv.width - CHART_PAD.l - CHART_PAD.r;
      const frac = Math.min(1, Math.max(0, (xCanvas - CHART_PAD.l) / Math.max(1, gw)));
      const idx = Math.round(frac * (n - 1));
      state.chartHoverIdx = idx;
      const tVal = state.history[idx] ? Number(state.history[idx].time) : NaN;
      const tTxt = Number.isFinite(tVal) ? 't ' + fix(tVal, 2) + ' s | ' : '';
      setText(
        $('charts-inspect'),
        tTxt + 'Distal ATP ' + fix(state.series.atp[idx], 3) + ' mM | Track integrity ' +
        fix(state.series.integrity[idx], 3) + ' | Jam density ' + fix(state.series.jam[idx], 3)
      );
      renderCharts();
    });
    cv.addEventListener('mouseleave', () => {
      state.chartHoverIdx = -1;
      setText($('charts-inspect'), 'Hover charts to inspect exact values over time.');
      renderCharts();
    });
  });

  const toggleMap = [['prof-atp', 'atp'], ['prof-pcr', 'pcr'], ['prof-stress', 'stress'], ['prof-broken', 'broken'], ['prof-ca', 'ca'], ['prof-ros', 'ros']];
  toggleMap.forEach(([id, key]) => {
    const box = $(id);
    if (!box) return;
    box.addEventListener('change', () => {
      state.profileLayers[key] = !!box.checked;
      const f = currentFrame();
      if (f) renderSpatialProfile(f);
    });
  });
  const profLog = $('prof-log');
  if (profLog) {
    profLog.addEventListener('change', () => {
      state.profLog = !!profLog.checked;
      const f = currentFrame();
      if (f) renderSpatialProfile(f);
    });
  }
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

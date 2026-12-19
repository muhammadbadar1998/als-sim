import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';
import { canvasPalette } from './theme.js';

const IS_LE = new Uint32Array(new Uint8Array([1, 0, 0, 0]).buffer)[0] === 1;
const CODE_HEX = [null, '#46c99a', '#56b4e9', '#cc79a7', '#e69f00', '#ff5a3c'];

function packRGB(r, g, b) {
  return IS_LE
    ? ((255 << 24) | ((b & 255) << 16) | ((g & 255) << 8) | (r & 255)) >>> 0
    : (((r & 255) << 24) | ((g & 255) << 16) | ((b & 255) << 8) | 255) >>> 0;
}

function hexToRGB32(hex) {
  const n = parseInt(hex.slice(1), 16);
  return packRGB((n >> 16) & 255, (n >> 8) & 255, n & 255);
}

const CODE_RGB32 = CODE_HEX.map((c) => (c ? hexToRGB32(c) : 0));

let lastWinFetch = 0;
let microFetchBusy = false;
let lastCargoWin = null;
let twinBufA = null;
let twinBufB = null;

function cargoColor(cs) {
  switch (cs) {
    case 1: return '#46c99a';
    case 2: return '#56b4e9';
    case 3: return '#cc79a7';
    case 4: return '#e69f00';
    case 5: return '#ff5a3c';
    default: return '#8b9bb4';
  }
}

export function renderMicroscope(win) {
  const cv = $('microscope');
  if (!cv) return;
  const pal = canvasPalette();
  cv.width = 1000;
  cv.height = 240;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);

  if (!win) {
    ctx.fillStyle = pal.muted;
    ctx.font = '12px system-ui, sans-serif';
    ctx.fillText('Open microscope to inspect individual mitochondria.', 18, 30);
    return;
  }

  const padL = 32;
  const padR = 14;
  const padT = 16;
  const padB = 26;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;
  const lanes = Math.max(1, win.lanes || 8);
  const lh = gh / lanes;
  const span = Math.max(1, win.x_max - win.x_min);
  const xOf = (um) => padL + ((um - win.x_min) / span) * gw;

  // Draw ROS crimson haze and Ca2+ cyan glow behind tracks.
  const bStart = Math.floor(win.x_min / (win.bin_um || 5));
  const rosArr = win.ros || [];
  const caArr = win.ca || [];
  for (let i = 0; i < rosArr.length; i++) {
    const x0 = xOf((bStart + i) * (win.bin_um || 5));
    const bw = Math.max(2, ((win.bin_um || 5) / span) * gw);
    const rv = Number(rosArr[i]) || 0;
    if (rv > 0.05) {
      ctx.fillStyle = 'rgba(220, 38, 38, ' + Math.min(0.45, rv * 0.45).toFixed(2) + ')';
      ctx.fillRect(x0, padT, bw, gh);
    }
    const cvVal = Number(caArr[i]) || 0;
    if (cvVal > 0.1) {
      ctx.fillStyle = 'rgba(14, 165, 233, ' + Math.min(0.35, cvVal * 0.15).toFixed(2) + ')';
      ctx.fillRect(x0, padT, bw, gh);
    }
  }

  // Draw microtubule rails and broken gaps.
  const brokenSet = new Set(win.broken || []);
  const bins = win.bins || 400;
  for (let lane = 0; lane < lanes; lane++) {
    const cy = padT + (lane + 0.5) * lh;
    ctx.strokeStyle = pal.light ? '#94a3b8' : '#334155';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(padL, cy);
    ctx.lineTo(padL + gw, cy);
    ctx.stroke();

    ctx.fillStyle = pal.muted;
    ctx.font = '10px ui-monospace, monospace';
    ctx.textAlign = 'right';
    ctx.textBaseline = 'middle';
    ctx.fillText('L' + lane, padL - 6, cy);

    const binCount = Math.ceil(span / (win.bin_um || 5)) + 1;
    for (let k = 0; k < binCount; k++) {
      const b = bStart + k;
      if (brokenSet.has(lane * bins + b)) {
        const bx = xOf(b * (win.bin_um || 5));
        const bw = Math.max(4, ((win.bin_um || 5) / span) * gw);
        ctx.fillStyle = pal.bg;
        ctx.fillRect(bx, cy - 5, bw, 10);
        ctx.strokeStyle = '#ff3b5c';
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.moveTo(bx, cy - 6);
        ctx.lineTo(bx + 2, cy + 6);
        ctx.moveTo(bx + bw - 2, cy - 6);
        ctx.lineTo(bx + bw, cy + 6);
        ctx.stroke();
      }
    }
  }

  // Physical NMJ retraction wall if retracted > 0.
  const effEnd = (win.length_um || 2000) - (win.retracted_um || 0);
  if (win.retracted_um > 0 && effEnd >= win.x_min && effEnd <= win.x_max) {
    const wx = xOf(effEnd);
    ctx.fillStyle = 'rgba(220, 38, 38, 0.25)';
    ctx.fillRect(wx, padT, padL + gw - wx, gh);
    ctx.strokeStyle = '#dc2626';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(wx, padT);
    ctx.lineTo(wx, padT + gh);
    ctx.stroke();
  }

  // Individual rod-shaped mitochondria scaled by Size, colored by state, with clamps & chevrons.
  const list = win.cargo || [];
  for (const c of list) {
    const cx = xOf(c.x);
    const cy = padT + (c.lane + 0.5) * lh;
    const len = Math.max(10, Math.min(34, (c.size || 1) * (18 * 200 / span)));
    const h = Math.max(6, Math.min(14, lh * 0.52));
    const col = cargoColor(c.state);

    // Selected cargo ring.
    if (state.selectedCargoId === c.index) {
      ctx.strokeStyle = pal.light ? '#0f172a' : '#f8fafc';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.roundRect(cx - len / 2 - 3, cy - h / 2 - 3, len + 6, h + 6, 6);
      ctx.stroke();
    }

    // Organelle body.
    ctx.globalAlpha = Math.max(0.35, Math.min(1, 0.35 + 0.65 * (c.health || 0)));
    ctx.fillStyle = col;
    ctx.beginPath();
    ctx.roundRect(cx - len / 2, cy - h / 2, len, h, h / 2);
    ctx.fill();
    ctx.globalAlpha = 1;

    // Anchored SNPH clamp bar.
    if (c.state === 4) {
      ctx.fillStyle = pal.light ? '#0f172a' : '#fff7ed';
      ctx.fillRect(cx - 2, cy - h / 2 - 3, 4, h + 6);
    } else if (c.state === 1 || c.state === 2) {
      // Directional chevron.
      ctx.strokeStyle = pal.light ? '#0f172a' : '#0b0e11';
      ctx.lineWidth = 1.5;
      ctx.beginPath();
      if (c.state === 1) {
        ctx.moveTo(cx - 2, cy - 3);
        ctx.lineTo(cx + 2, cy);
        ctx.lineTo(cx - 2, cy + 3);
      } else {
        ctx.moveTo(cx + 2, cy - 3);
        ctx.lineTo(cx - 2, cy);
        ctx.lineTo(cx + 2, cy + 3);
      }
      ctx.stroke();
    }
  }

  // Distance axis ticks.
  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textBaseline = 'alphabetic';
  for (let i = 0; i <= 4; i++) {
    const frac = i / 4;
    const tx = padL + frac * gw;
    const um = win.x_min + frac * span;
    ctx.textAlign = i === 0 ? 'left' : (i === 4 ? 'right' : 'center');
    ctx.fillText(fix(um, 0) + (i === 4 ? ' um' : ''), tx, cv.height - 6);
  }
  ctx.textAlign = 'left';
}

export async function refreshMicroscope(force) {
  const details = $('microscope-panel');
  if (details && !details.open && !force) return;
  const now = Date.now();
  if (!force && (microFetchBusy || now - lastWinFetch < 160)) return;
  microFetchBusy = true;
  lastWinFetch = now;
  try {
    const xMin = state.microPos || 0;
    const span = state.microSpan || 200;
    const win = await getJSON('/api/cargo?x_min=' + encodeURIComponent(String(xMin)) + '&x_max=' + encodeURIComponent(String(xMin + span)));
    lastCargoWin = win;
    renderMicroscope(win);
    if (state.selectedCargoId >= 0) {
      fetchCargoDetail(state.selectedCargoId);
    }
  } catch (e) {
    setStatus('cargo-state', 'Microscope data unavailable: ' + e.message, 'error');
  } finally {
    microFetchBusy = false;
  }
}

async function fetchCargoDetail(idx) {
  try {
    const d = await getJSON('/api/cargo/' + idx);
    setText($('cargo-detail'),
      'Cargo #' + d.index + ' | x ' + fix(d.x, 1) + ' um (L' + d.lane + ') | ' + d.state_label +
      ' | motor ' + d.motor_label + (d.attached ? ' (attached)' : ' (detached)') +
      ' | health ' + fix(d.health, 2) + ' | size ' + fix(d.size, 2) + ' | SNPH ' + fix(d.snph, 2) +
      ' | ATP ' + fix(d.local_atp, 2) + ' mM | Ca2+ ' + fix(d.local_ca, 2) + ' uM | ROS ' + fix(d.local_ros, 2) +
      ' | track ' + (d.track_broken ? 'BROKEN' : fix(d.track_integrity, 2)) +
      ' | reason: ' + d.stop_reason);
    setStatus('cargo-state', '', null);
  } catch (e) {
    state.selectedCargoId = -1;
    setText($('cargo-detail'), 'Selected mitochondrion was recycled or fused.');
  }
}

export async function perturb(payload) {
  try {
    const res = await postJSON('/api/perturb', payload);
    if (res.values) {
      state.values = res.values;
      hooks.syncQuickControls();
    }
    if (res.marker) {
      state.markers.push(res.marker);
      if (state.markers.length > 64) state.markers.shift();
    }
    if (res.status) hooks.applyStatus(res.status);
    if (res.telemetry) hooks.applyTelemetry(res.telemetry);
    hooks.renderAll();
    refreshMicroscope(true);
    setStatus('perturb-state', (res.marker ? res.marker.label : 'Perturbation') + ' applied.', 'ok');
  } catch (e) {
    setStatus('perturb-state', 'Perturbation failed: ' + e.message, 'error');
  }
}

function renderTwinAxon(canvasId, view, isA) {
  const cv = $(canvasId);
  if (!cv) return;
  const pal = canvasPalette();
  const g = (view && view.status && view.status.geometry) || { lanes: 8, bins: 400 };
  const lanes = Math.max(1, g.lanes || 8);
  const bins = Math.max(1, g.bins || 400);
  cv.width = 1000;
  cv.height = Math.max(88, lanes * 14);
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);
  if (!view || !view.codes) return;

  const decode = (v) => {
    if (!v) return [];
    if (Array.isArray(v)) return v;
    const bin = atob(v);
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
    return out;
  };
  const codes = decode(view.codes);
  const tracks = decode(view.tracks);
  let buf = isA ? twinBufA : twinBufB;
  if (!buf || buf.width !== bins || buf.height !== lanes) {
    const c = document.createElement('canvas');
    c.width = bins;
    c.height = lanes;
    const bc = c.getContext('2d');
    buf = { canvas: c, ctx: bc, img: bc.createImageData(bins, lanes), width: bins, height: lanes };
    if (isA) twinBufA = buf;
    else twinBufB = buf;
  }
  const px = new Uint32Array(buf.img.data.buffer);
  const brokenRGB = pal.light ? packRGB(239, 68, 68) : packRGB(185, 28, 48);
  for (let i = 0; i < lanes * bins; i++) {
    const code = codes[i] || 0;
    if (code && CODE_RGB32[code]) {
      px[i] = CODE_RGB32[code];
    } else if (tracks[i] === 0 && tracks.length > i) {
      px[i] = brokenRGB;
    } else {
      const f = (tracks[i] || 0) / 255;
      const v = pal.light ? Math.round(196 + f * 44) : Math.round(20 + f * 44);
      px[i] = packRGB(v, v + 5, v + 11);
    }
  }
  buf.ctx.putImageData(buf.img, 0, 0);
  ctx.save();
  ctx.imageSmoothingEnabled = false;
  ctx.drawImage(buf.canvas, 0, 0, cv.width, cv.height);
  ctx.restore();
}

export function applyTwinState(tv) {
  if (!tv || !tv.active) {
    setStatus('twin-state', 'Twin comparison idle.', null);
    return;
  }
  renderTwinAxon('twin-axon-a', tv.a, true);
  renderTwinAxon('twin-axon-b', tv.b, false);
  const tA = (tv.a && tv.a.telemetry) || {};
  const tB = (tv.b && tv.b.telemetry) || {};
  setText($('twin-label-a'), (tv.label_a || tv.preset_a) + ' | t ' + fix(tA.time, 1) + 's | ATP ' + fix(tA.distal_atp, 2) + ' mM | track ' + fix(tA.mean_track_integrity, 3) + ' | jam ' + fix(tA.true_jam_fraction, 3));
  setText($('twin-label-b'), (tv.label_b || tv.preset_b) + ' | t ' + fix(tB.time, 1) + 's | ATP ' + fix(tB.distal_atp, 2) + ' mM | track ' + fix(tB.mean_track_integrity, 3) + ' | jam ' + fix(tB.true_jam_fraction, 3));
  const fmt = (v) => (v >= 0 ? '+' : '') + fix(v, 3);
  setText($('twin-delta'), 'Delta (B - A): ATP ' + fmt(tv.delta_atp) + ' mM | Track ' + fmt(tv.delta_track) + ' | Jam ' + fmt(tv.delta_jam) + ' | ROS ' + fmt(tv.delta_ros));
  setStatus('twin-state', 'Running synchronized seed ' + tv.seed + ' at ' + fix(tv.speed, 1) + 'x.', 'ok');
}

function populateTwinSelects() {
  const presets = state.presets || [];
  for (const [id, def] of [['twin-preset-a', 'stmn2-loss-snph-release'], ['twin-preset-b', 'dual-rescue']]) {
    const sel = $(id);
    if (!sel || sel.options.length > 0) continue;
    for (const p of presets) {
      const opt = document.createElement('option');
      opt.value = p.name;
      opt.textContent = p.label;
      if (p.name === def) opt.selected = true;
      sel.appendChild(opt);
    }
  }
}

export function initMicroscope() {
  const panel = $('microscope-panel');
  if (panel) {
    panel.addEventListener('toggle', () => {
      if (panel.open) refreshMicroscope(true);
    });
  }
  const pos = $('micro-pos');
  const span = $('micro-span');
  const updateRange = () => {
    const maxLen = (state.geometry && state.geometry.length_um) || 2000;
    const s = Number(span ? span.value : 200) || 200;
    state.microSpan = s;
    if (pos) {
      pos.max = String(Math.max(0, maxLen - s));
      if (Number(pos.value) > maxLen - s) pos.value = String(Math.max(0, maxLen - s));
      state.microPos = Number(pos.value) || 0;
    }
    setText($('micro-window-label'), fix(state.microPos, 0) + ' to ' + fix(state.microPos + state.microSpan, 0) + ' um');
    hooks.renderAll();
    refreshMicroscope(true);
  };
  if (pos) pos.addEventListener('input', updateRange);
  if (span) span.addEventListener('change', updateRange);

  // Tool mode chips: Inspect vs Laser Sever
  document.querySelectorAll('[data-tool]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.labTool = btn.dataset.tool || 'inspect';
      document.querySelectorAll('[data-tool]').forEach((b) => {
        b.setAttribute('aria-pressed', b.dataset.tool === state.labTool ? 'true' : 'false');
      });
      setStatus('perturb-state', state.labTool === 'laser' ? 'Laser Sever active: click the axon or microscope to sever a 15 um segment.' : 'Inspect mode active.', null);
    });
  });

  // Click on microscope to either sever or inspect/follow individual mitochondrion.
  const cv = $('microscope');
  if (cv) {
    cv.addEventListener('click', (ev) => {
      if (!lastCargoWin) return;
      const rect = cv.getBoundingClientRect();
      const xCanvas = ((ev.clientX - rect.left) / rect.width) * cv.width;
      const yCanvas = ((ev.clientY - rect.top) / rect.height) * cv.height;
      const padL = 32;
      const padR = 14;
      const padT = 16;
      const padB = 26;
      const gw = cv.width - padL - padR;
      const gh = cv.height - padT - padB;
      const um = lastCargoWin.x_min + ((xCanvas - padL) / gw) * (lastCargoWin.x_max - lastCargoWin.x_min);
      if (state.labTool === 'laser') {
        perturb({ action: 'laser_sever', x_min: Math.max(0, um - 7.5), x_max: um + 7.5 });
        return;
      }
      const lanes = Math.max(1, lastCargoWin.lanes || 8);
      const lane = Math.min(lanes - 1, Math.max(0, Math.floor(((yCanvas - padT) / gh) * lanes)));
      let best = -1;
      let bestD = Infinity;
      for (const c of lastCargoWin.cargo || []) {
        if (c.lane !== lane) continue;
        const d = Math.abs(c.x - um);
        if (d < bestD) {
          bestD = d;
          best = c.index;
        }
      }
      if (best >= 0 && bestD <= 25) {
        state.selectedCargoId = best;
        fetchCargoDetail(best);
        renderMicroscope(lastCargoWin);
      }
    });
  }

  // Click on main axon canvas while in Laser Sever mode.
  const axon = $('axon');
  if (axon) {
    axon.addEventListener('click', (ev) => {
      if (state.labTool !== 'laser') return;
      const rect = axon.getBoundingClientRect();
      const xCanvas = ((ev.clientX - rect.left) / rect.width) * axon.width;
      const gw = axon.width - 40;
      const frac = Math.min(1, Math.max(0, (xCanvas - 30) / Math.max(1, gw)));
      const um = frac * ((state.geometry && state.geometry.length_um) || 2000);
      perturb({ action: 'laser_sever', x_min: Math.max(0, um - 10), x_max: um + 10 });
    });
  }

  const bindClick = (id, fn) => { const el = $(id); if (el) el.addEventListener('click', fn); };
  bindClick('btn-tetanic', () => perturb({ action: 'tetanic_burst', intensity: 1.5, label: 'Tetanic burst (1.5x)' }));
  bindClick('btn-dose-stmn2', () => perturb({ action: 'dose', label: 'Dose STMN2 ASO (0.85)', params: { stmn2: 0.85 } }));
  bindClick('btn-dose-goldilocks', () => perturb({ action: 'dose', label: 'Dose Partial SNPH (0.22)', params: { snph_anchor: 0.22, snph_release: 0.40 } }));
  bindClick('btn-dose-snph-ko', () => perturb({ action: 'dose', label: 'Dose SNPH KO (0.02)', params: { snph_anchor: 0.02, snph_release: 0.80 } }));

  // Intervention timeline templates
  const sendSchedule = async (events, msg) => {
    try {
      const res = await postJSON('/api/schedule', { events });
      setStatus('schedule-state', msg + ' (' + ((res.events || []).length) + ' event(s)).', 'ok');
    } catch (e) {
      setStatus('schedule-state', 'Schedule failed: ' + e.message, 'error');
    }
  };
  bindClick('btn-sched-ramp', () => sendSchedule([
    { target_key: 'stmn2', mode: 'ramp', time_s: 0, end_time_s: 300, off_value: 0.80, value: 0.10, label: 'TDP-43 decline' },
  ], 'Installed TDP-43 decline ramp'));
  bindClick('btn-sched-delayed', () => sendSchedule([
    { target_key: 'stmn2', mode: 'ramp', time_s: 0, end_time_s: 300, off_value: 0.80, value: 0.10, label: 'TDP-43 decline' },
    { target_key: 'stmn2', mode: 'step', time_s: 180, value: 0.85, label: 'Delayed STMN2 ASO' },
  ], 'Installed delayed STMN2 ASO @ 180 s'));
  bindClick('btn-sched-pulse', () => sendSchedule([
    { target_key: 'snph_anchor', mode: 'pulse', time_s: 0, period_s: 60, duty_cycle: 0.35, value: 0.05, off_value: 0.62, label: 'Pulsed SNPH' },
    { target_key: 'snph_release', mode: 'pulse', time_s: 0, period_s: 60, duty_cycle: 0.35, value: 0.80, off_value: 0.15, label: 'Pulsed release' },
  ], 'Installed pulsed SNPH chronotherapy (60s / 35% duty)'));
  bindClick('btn-sched-clear', () => sendSchedule([], 'Schedule cleared'));

  // Twin axons controls
  bindClick('btn-twin-toggle', async () => {
    const panelTwin = $('twin-panel');
    if (!panelTwin) return;
    panelTwin.hidden = !panelTwin.hidden;
    if (!panelTwin.hidden) {
      if (!state.presets || state.presets.length === 0) {
        try {
          const data = await getJSON('/api/presets');
          state.presets = data.presets || [];
        } catch (e) { /* keep defaults */ }
      }
      populateTwinSelects();
      panelTwin.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  });
  bindClick('btn-twin-start', async () => {
    const a = $('twin-preset-a') ? $('twin-preset-a').value : 'stmn2-loss-snph-release';
    const b = $('twin-preset-b') ? $('twin-preset-b').value : 'dual-rescue';
    const seed = parseInt($('twin-seed') ? $('twin-seed').value : '7', 10) || 7;
    const speed = parseFloat($('twin-speed') ? $('twin-speed').value : '8') || 8;
    try {
      const tv = await postJSON('/api/twin/start', { preset_a: a, preset_b: b, seed, speed });
      applyTwinState(tv);
    } catch (e) {
      setStatus('twin-state', 'Twin start failed: ' + e.message, 'error');
    }
  });
  bindClick('btn-twin-stop', async () => {
    try {
      await postJSON('/api/twin/stop', {});
      setStatus('twin-state', 'Twin comparison stopped.', null);
    } catch (e) {
      setStatus('twin-state', 'Twin stop failed: ' + e.message, 'error');
    }
  });
}

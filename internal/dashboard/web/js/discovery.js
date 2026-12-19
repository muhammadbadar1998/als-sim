import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';
import { canvasPalette } from './theme.js';

const ARM_COLORS = ['#46c99a', '#56b4e9', '#e69f00', '#df6b55', '#cc79a7', '#a3e635'];

let discTimer = null;
let discES = null;
let lastDiscResult = null;

function metricValue(cell, metric, blissMap) {
  switch (metric) {
    case 'survival': return Number(cell.survival_fraction) || 0;
    case 'retracted': return Number(cell.retracted_mean) || 0;
    case 'track': return Number(cell.track_mean) || 0;
    case 'jam': return Number(cell.true_jam_mean) || 0;
    case 'ros': return Number(cell.ros_mean) || 0;
    case 'ca': return Number(cell.ca_mean) || 0;
    case 'median_surv': return Number(cell.median_survival_s) >= 0 ? Number(cell.median_survival_s) : 0;
    case 'bliss': {
      const b = blissMap.get(cell.xi + '|' + cell.yi);
      return b ? Number(b.synergy_surv) || 0 : 0;
    }
    default: return Number(cell.atp_mean) || 0;
  }
}

function drawDiscoveryMain(res) {
  const cv = $('disc-canvas');
  if (!cv || !res || !res.cells || res.cells.length === 0) return;
  const pal = canvasPalette();
  cv.width = 760;
  cv.height = 340;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);

  const cfg = res.config || {};
  const cells = res.cells;
  const metric = $('disc-metric') ? $('disc-metric').value : 'atp';
  const blissMap = new Map((res.bliss || []).map((b) => [b.xi + '|' + b.yi, b]));
  const padL = 58;
  const padR = 18;
  const padT = 24;
  const padB = 42;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;

  const is1D = !cfg.axis_y_param || cfg.y_steps <= 1;
  let minV = Infinity;
  let maxV = -Infinity;
  for (const c of cells) {
    const v = metricValue(c, metric, blissMap);
    if (v < minV) minV = v;
    if (v > maxV) maxV = v;
  }
  if (!Number.isFinite(minV)) minV = 0;
  if (!Number.isFinite(maxV) || maxV <= minV) maxV = minV + 1;

  if (is1D) {
    ctx.strokeStyle = pal.axis;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(padL, padT);
    ctx.lineTo(padL, padT + gh);
    ctx.lineTo(padL + gw, padT + gh);
    ctx.stroke();

    const xOf = (i) => padL + (cells.length === 1 ? 0.5 : i / (cells.length - 1)) * gw;
    const yOf = (v) => padT + gh - ((v - minV) / (maxV - minV || 1)) * gh;

    if (metric === 'atp') {
      ctx.fillStyle = pal.light ? 'rgba(15,118,110,0.12)' : 'rgba(70,201,154,0.15)';
      ctx.beginPath();
      cells.forEach((c, i) => {
        const y = yOf(Math.max(minV, Math.min(maxV, c.atp_ci95_high)));
        if (i === 0) ctx.moveTo(xOf(i), y);
        else ctx.lineTo(xOf(i), y);
      });
      for (let i = cells.length - 1; i >= 0; i--) {
        ctx.lineTo(xOf(i), yOf(Math.max(minV, Math.min(maxV, cells[i].atp_ci95_low))));
      }
      ctx.closePath();
      ctx.fill();
    }

    ctx.strokeStyle = pal.atpLine;
    ctx.lineWidth = 2.5;
    ctx.beginPath();
    cells.forEach((c, i) => {
      const v = metricValue(c, metric, blissMap);
      if (i === 0) ctx.moveTo(xOf(i), yOf(v));
      else ctx.lineTo(xOf(i), yOf(v));
    });
    ctx.stroke();

    cells.forEach((c, i) => {
      const v = metricValue(c, metric, blissMap);
      ctx.fillStyle = pal.atpLine;
      ctx.beginPath();
      ctx.arc(xOf(i), yOf(v), 4, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = pal.muted;
      ctx.font = '10px ui-monospace, monospace';
      ctx.textAlign = 'center';
      ctx.fillText(fix(c.x_val, 2), xOf(i), padT + gh + 15);
    });
    ctx.textAlign = 'right';
    ctx.fillStyle = pal.muted;
    ctx.fillText(fix(maxV, 2), padL - 6, padT + 9);
    ctx.fillText(fix(minV, 2), padL - 6, padT + gh);
    ctx.textAlign = 'center';
    ctx.fillText(cfg.axis_x_param || 'x', padL + gw / 2, cv.height - 6);
    ctx.textAlign = 'left';
    return;
  }

  // 2D heatmap.
  const nx = Math.max(1, cfg.x_steps || 1);
  const ny = Math.max(1, cfg.y_steps || 1);
  const cw = gw / nx;
  const ch = gh / ny;
  for (const c of cells) {
    const v = metricValue(c, metric, blissMap);
    const f = Math.min(1, Math.max(0, (v - minV) / (maxV - minV || 1)));
    const r = Math.round(96 + (70 - 96) * f);
    const g = Math.round(42 + (201 - 42) * f);
    const b = Math.round(52 + (154 - 52) * f);
    const x = padL + c.xi * cw;
    const y = padT + (ny - 1 - c.yi) * ch;
    ctx.fillStyle = 'rgb(' + r + ',' + g + ',' + b + ')';
    ctx.fillRect(x, y, Math.ceil(cw), Math.ceil(ch));
    ctx.strokeStyle = pal.cellStroke;
    ctx.strokeRect(x, y, Math.ceil(cw), Math.ceil(ch));
    if (nx <= 8 && ny <= 8) {
      ctx.fillStyle = pal.cellBadgeInk;
      ctx.font = '11px ui-monospace, monospace';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(fix(v, 2), x + cw / 2, y + ch / 2);
    }
  }
  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'center';
  ctx.fillText((cfg.axis_x_param || 'x') + ' [' + fix(cfg.x_min, 2) + ' .. ' + fix(cfg.x_max, 2) + ']', padL + gw / 2, cv.height - 6);
  ctx.save();
  ctx.translate(14, padT + gh / 2);
  ctx.rotate(-Math.PI / 2);
  ctx.fillText((cfg.axis_y_param || 'y') + ' [' + fix(cfg.y_min, 2) + ' .. ' + fix(cfg.y_max, 2) + ']', 0, 0);
  ctx.restore();
}

function drawKaplanMeier(res) {
  const cv = $('disc-km-canvas');
  if (!cv || !res || !res.cells || res.cells.length === 0) return;
  const pal = canvasPalette();
  cv.width = 500;
  cv.height = 240;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);

  const padL = 46;
  const padR = 14;
  const padT = 18;
  const padB = 34;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;
  const maxT = Math.max(1, (res.config && res.config.duration_s) || 120);

  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(padL, padT);
  ctx.lineTo(padL, padT + gh);
  ctx.lineTo(padL + gw, padT + gh);
  ctx.stroke();

  const arms = res.cells.slice(0, 6);
  arms.forEach((cell, idx) => {
    const km = cell.km || [];
    if (km.length === 0) return;
    ctx.strokeStyle = ARM_COLORS[idx % ARM_COLORS.length];
    ctx.lineWidth = 2;
    ctx.beginPath();
    km.forEach((pt, j) => {
      const x = padL + (pt.time_s / maxT) * gw;
      const y = padT + gh - pt.survival_prob * gh;
      if (j === 0) ctx.moveTo(x, y);
      else {
        const prevY = padT + gh - km[j - 1].survival_prob * gh;
        ctx.lineTo(x, prevY);
        ctx.lineTo(x, y);
      }
    });
    ctx.stroke();
    ctx.fillStyle = ARM_COLORS[idx % ARM_COLORS.length];
    ctx.font = '10px ui-monospace, monospace';
    ctx.fillText('x=' + fix(cell.x_val, 2), padL + 8 + idx * 62, padT + 10);
  });

  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'right';
  ctx.fillText('1.0', padL - 5, padT + 8);
  ctx.fillText('0.0', padL - 5, padT + gh);
  ctx.textAlign = 'left';
  ctx.fillText('0s', padL, cv.height - 10);
  ctx.textAlign = 'right';
  ctx.fillText(fix(maxT, 0) + 's', padL + gw, cv.height - 10);
  ctx.textAlign = 'left';
}

function drawTrajectories(res) {
  const cv = $('disc-traj-canvas');
  if (!cv || !res || !res.cells || res.cells.length === 0) return;
  const pal = canvasPalette();
  cv.width = 500;
  cv.height = 240;
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, cv.width, cv.height);

  const arms = res.cells.slice(0, 6).filter((c) => c.checkpoints && c.checkpoints.length >= 2);
  if (arms.length === 0) {
    ctx.fillStyle = pal.muted;
    ctx.font = '12px system-ui, sans-serif';
    ctx.fillText('Provide >= 2 checkpoints (e.g. 60,120,300) to plot trajectories.', 14, 28);
    return;
  }

  const padL = 46;
  const padR = 14;
  const padT = 18;
  const padB = 34;
  const gw = cv.width - padL - padR;
  const gh = cv.height - padT - padB;
  let maxT = 1;
  let maxY = 3;
  for (const a of arms) {
    for (const cp of a.checkpoints) {
      if (cp.time_s > maxT) maxT = cp.time_s;
      if (cp.atp_ci95_high > maxY) maxY = cp.atp_ci95_high;
    }
  }
  ctx.strokeStyle = pal.axis;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(padL, padT);
  ctx.lineTo(padL, padT + gh);
  ctx.lineTo(padL + gw, padT + gh);
  ctx.stroke();

  arms.forEach((a, idx) => {
    const col = ARM_COLORS[idx % ARM_COLORS.length];
    ctx.strokeStyle = col;
    ctx.lineWidth = 2;
    ctx.beginPath();
    a.checkpoints.forEach((cp, j) => {
      const x = padL + (cp.time_s / maxT) * gw;
      const y = padT + gh - Math.min(1, cp.atp_mean / maxY) * gh;
      if (j === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    });
    ctx.stroke();
    ctx.fillStyle = col;
    ctx.font = '10px ui-monospace, monospace';
    ctx.fillText('x=' + fix(a.x_val, 2), padL + 8 + idx * 62, padT + 10);
  });

  ctx.fillStyle = pal.muted;
  ctx.font = '10px ui-monospace, monospace';
  ctx.textAlign = 'right';
  ctx.fillText(fix(maxY, 1), padL - 5, padT + 8);
  ctx.fillText('0', padL - 5, padT + gh);
  ctx.textAlign = 'right';
  ctx.fillText(fix(maxT, 0) + 's', padL + gw, cv.height - 10);
  ctx.textAlign = 'left';
}

function renderDiscovery(snap) {
  const res = snap && snap.result;
  if (!res) return;
  lastDiscResult = res;
  drawDiscoveryMain(res);
  drawKaplanMeier(res);
  drawTrajectories(res);

  const regBody = $('disc-regimes-body');
  if (regBody) {
    regBody.textContent = '';
    const regimes = res.regimes || [];
    if (regimes.length === 0) {
      const tr = document.createElement('tr');
      const td = document.createElement('td');
      td.colSpan = 3;
      td.className = 'hint';
      td.textContent = 'No statistically supported non-monotonic peaks or temporal reversals flagged in this grid.';
      tr.appendChild(td);
      regBody.appendChild(tr);
    } else {
      for (const f of regimes) {
        const tr = document.createElement('tr');
        for (const v of [f.kind, f.summary, f.detail]) {
          const td = document.createElement('td');
          td.textContent = v;
          tr.appendChild(td);
        }
        regBody.appendChild(tr);
      }
    }
  }

  const ctBody = $('disc-contrasts-body');
  if (ctBody) {
    ctBody.textContent = '';
    const cts = res.contrasts || [];
    if (cts.length === 0) {
      const tr = document.createElement('tr');
      const td = document.createElement('td');
      td.colSpan = 9;
      td.className = 'hint';
      td.textContent = 'Need at least 2 cells and 2 replicates for Holm-adjusted paired contrasts.';
      tr.appendChild(td);
      ctBody.appendChild(tr);
    } else {
      for (const ct of cts) {
        const tr = document.createElement('tr');
        const vals = [
          fix(ct.x_val, 3),
          fix(ct.y_val, 3),
          String(ct.n),
          (ct.mean_diff >= 0 ? '+' : '') + fix(ct.mean_diff, 3),
          '[' + fix(ct.ci95_low, 2) + ', ' + fix(ct.ci95_high, 2) + ']',
          '[' + fix(ct.bca_low, 2) + ', ' + fix(ct.bca_high, 2) + ']',
          fix(ct.cohens_d, 2),
          Number(ct.p_adj_holm).toExponential(2),
          ct.significant ? 'yes' : 'no',
        ];
        vals.forEach((v, idx) => {
          const td = document.createElement('td');
          td.textContent = v;
          if (idx === 8) td.className = ct.significant ? 'verdict-ok' : 'hint';
          else td.className = 'mono';
          tr.appendChild(td);
        });
        ctBody.appendChild(tr);
      }
    }
  }

  const csvLink = $('disc-csv');
  const mdLink = $('disc-md');
  if (csvLink && snap.id) {
    csvLink.href = '/api/discovery/' + encodeURIComponent(snap.id) + '/export.csv';
    csvLink.hidden = false;
  }
  if (mdLink && snap.id) {
    mdLink.href = '/api/discovery/' + encodeURIComponent(snap.id) + '/report.md';
    mdLink.hidden = false;
  }
}

function stopDiscStream() {
  if (discTimer) { clearInterval(discTimer); discTimer = null; }
  if (discES) { discES.close(); discES = null; }
}

async function pollDiscovery(id) {
  try {
    const st = await getJSON('/api/discovery/' + encodeURIComponent(id));
    const bar = $('disc-progress');
    if (bar) {
      bar.max = Math.max(1, st.total || 1);
      bar.value = st.done || 0;
    }
    if (st.status === 'running') {
      setStatus('disc-state', 'Running ' + st.done + ' / ' + st.total + ' simulations...', null);
      return;
    }
    stopDiscStream();
    const cancel = $('btn-disc-cancel');
    if (cancel) cancel.hidden = true;
    if (st.status === 'done') {
      setStatus('disc-state', 'Discovery complete (' + st.total + ' runs).', 'ok');
      renderDiscovery(st);
    } else {
      setStatus('disc-state', 'Discovery ' + st.status + (st.error ? ': ' + st.error : '.'), st.status === 'error' ? 'error' : null);
    }
  } catch (e) {
    setStatus('disc-state', 'Discovery poll error: ' + e.message, 'error');
  }
}

const DISC_TEMPLATES = {
  'v9-biogenesis-mitophagy': {
    label: 'Biogenesis x Mitophagy (v9-H1)',
    preset: 'v7-coupled-als',
    x: 'mitophagy_rate', xMin: '0', xMax: '0.15', xSteps: '4',
    y: 'spawn_rate', yMin: '0.5', yMax: '8.0', ySteps: '3',
    metric: 'retracted', duration: '300', replicates: '4', seed: '9001', checkpoints: '120,240,300',
  },
  'v9-fission-mitophagy': {
    label: 'Asym Fission x Mitophagy (v9-H2)',
    preset: 'v7-ff-motor-neuron',
    x: 'fission_asymmetry', xMin: '0', xMax: '0.30', xSteps: '3',
    y: 'mitophagy_rate', yMin: '0', yMax: '0.05', ySteps: '3',
    metric: 'retracted', duration: '300', replicates: '4', seed: '9101', checkpoints: '120,240,300',
  },
  'v9-glycolysis-mct1': {
    label: 'Glycolysis x MCT1 (v9-H3)',
    preset: 'v7-ff-motor-neuron',
    x: 'glycolysis_rate', xMin: '0', xMax: '4.0', xSteps: '3',
    y: 'lactate_clearance', yMin: '0.01', yMax: '1.0', ySteps: '3',
    metric: 'retracted', duration: '300', replicates: '4', seed: '9201', checkpoints: '120,240,300',
  },
};

export function initDiscovery() {
  const form = $('disc-form');
  if (!form) return;
  document.querySelectorAll('[data-disc-template]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const tpl = DISC_TEMPLATES[btn.getAttribute('data-disc-template')];
      if (!tpl) return;
      $('disc-preset').value = tpl.preset;
      $('disc-x').value = tpl.x;
      $('disc-x-min').value = tpl.xMin;
      $('disc-x-max').value = tpl.xMax;
      $('disc-x-steps').value = tpl.xSteps;
      $('disc-y').value = tpl.y;
      $('disc-y-min').value = tpl.yMin;
      $('disc-y-max').value = tpl.yMax;
      $('disc-y-steps').value = tpl.ySteps;
      $('disc-metric').value = tpl.metric;
      $('disc-duration').value = tpl.duration;
      $('disc-replicates').value = tpl.replicates;
      $('disc-seed').value = tpl.seed;
      $('disc-checkpoints').value = tpl.checkpoints;
      if (lastDiscResult) drawDiscoveryMain(lastDiscResult);
      setStatus('disc-state', 'Loaded v9 template: ' + tpl.label + '. Press Run discovery sweep to execute.', 'ok');
    });
  });
  const metricSel = $('disc-metric');
  if (metricSel) {
    metricSel.addEventListener('change', () => {
      if (lastDiscResult) drawDiscoveryMain(lastDiscResult);
    });
  }
  form.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    stopDiscStream();
    const cpRaw = ($('disc-checkpoints') ? $('disc-checkpoints').value : '').trim();
    const cps = cpRaw ? cpRaw.split(',').map((s) => Number(s.trim())).filter((n) => Number.isFinite(n) && n > 0) : [];
    const body = {
      axis_x_param: $('disc-x').value,
      x_min: Number($('disc-x-min').value),
      x_max: Number($('disc-x-max').value),
      x_steps: Math.round(Number($('disc-x-steps').value)),
      axis_y_param: $('disc-y').value,
      y_min: Number($('disc-y-min').value),
      y_max: Number($('disc-y-max').value),
      y_steps: Math.round(Number($('disc-y-steps').value)),
      base_preset: $('disc-preset').value,
      duration_s: Number($('disc-duration').value),
      replicates: Math.round(Number($('disc-replicates').value)),
      seed: Math.round(Number($('disc-seed').value)),
      checkpoints_s: cps,
    };
    try {
      setStatus('disc-state', 'Starting discovery sweep...', null);
      const started = await postJSON('/api/discovery/sweep', body);
      const cancel = $('btn-disc-cancel');
      if (cancel) {
        cancel.hidden = false;
        cancel.onclick = () => postJSON('/api/discovery/' + encodeURIComponent(started.id) + '/cancel', {});
      }
      discES = new EventSource('/api/discovery/' + encodeURIComponent(started.id) + '/events');
      discTimer = setInterval(() => pollDiscovery(started.id), 600);
      pollDiscovery(started.id);
    } catch (e) {
      setStatus('disc-state', 'Discovery start failed: ' + e.message, 'error');
    }
  });

  // Click any cell on the 1D/2D canvas to load it straight into Live Lab!
  const cv = $('disc-canvas');
  if (cv) {
    cv.addEventListener('click', async (ev) => {
      if (!lastDiscResult || !lastDiscResult.cells || lastDiscResult.cells.length === 0) return;
      const cfg = lastDiscResult.config;
      const rect = cv.getBoundingClientRect();
      const xCanvas = ((ev.clientX - rect.left) / rect.width) * cv.width;
      const frac = Math.min(1, Math.max(0, (xCanvas - 58) / (cv.width - 76)));
      const xi = Math.min(cfg.x_steps - 1, Math.max(0, Math.round(frac * (cfg.x_steps - 1))));
      let yi = 0;
      if (cfg.axis_y_param && cfg.y_steps > 1) {
        const yCanvas = ((ev.clientY - rect.top) / rect.height) * cv.height;
        const fy = Math.min(1, Math.max(0, 1 - (yCanvas - 24) / (cv.height - 66)));
        yi = Math.min(cfg.y_steps - 1, Math.max(0, Math.round(fy * (cfg.y_steps - 1))));
      }
      const cell = lastDiscResult.cells.find((c) => c.xi === xi && c.yi === yi);
      if (!cell) return;
      const patch = {};
      if (cfg.axis_x_param === 'snph_coupled') {
        patch.snph_anchor = cell.x_val;
        patch.snph_release = 0.80 + (0.02 - 0.80) * cell.x_val;
      } else if (cfg.axis_x_param !== 'intervention_time' && cfg.axis_x_param !== 'pulse_duty') {
        patch[cfg.axis_x_param] = cell.x_val;
      }
      if (cfg.axis_y_param && cfg.axis_y_param !== 'intervention_time' && cfg.axis_y_param !== 'pulse_duty') {
        if (cfg.axis_y_param === 'snph_coupled') {
          patch.snph_anchor = cell.y_val;
          patch.snph_release = 0.80 + (0.02 - 0.80) * cell.y_val;
        } else {
          patch[cfg.axis_y_param] = cell.y_val;
        }
      }
      if (Object.keys(patch).length > 0) {
        await hooks.applyParams(patch, 'live-state', 'Loaded discovery cell into Live Lab.');
        hooks.selectTab('live');
      }
    });
  }
}

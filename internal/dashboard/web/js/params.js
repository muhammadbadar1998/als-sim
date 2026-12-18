import { $, fix, getJSON, hooks, postJSON, setStatus, setText, state } from './state.js';

function isRestart(spec) {
  return spec.apply === 1 || spec.apply === 'restart';
}

function calibrationMap() {
  const map = new Map();
  for (const e of state.calibration || []) {
    if (e && e.key) map.set(e.key, e);
  }
  return map;
}

export function syncQuickControls() {
  document.querySelectorAll('[data-qc]').forEach((el) => {
    const key = el.dataset.qc;
    if (state.values[key] != null) {
      el.value = String(state.values[key]);
      const valEl = $(el.id + '-val');
      if (valEl) valEl.textContent = fix(state.values[key], key === 'pcr_shuttle' || key === 'glycolysis_rate' ? 1 : 2);
    }
  });
}

function paramRow(spec, cal) {
  const row = document.createElement('div');
  row.className = 'param-row';
  row.dataset.key = spec.key;

  const label = document.createElement('label');
  label.className = 'param-label';
  label.htmlFor = 'p-' + spec.key;

  const titleLine = document.createElement('span');
  titleLine.className = 'param-title-line';
  titleLine.textContent = spec.label;

  if (cal && cal.evidence_class) {
    const badge = document.createElement('span');
    badge.className = 'ev-badge ev-' + cal.evidence_class;
    badge.textContent = cal.evidence_class.replace(/_/g, ' ');
    titleLine.appendChild(badge);
  }
  label.appendChild(titleLine);

  const meta = document.createElement('span');
  meta.className = 'hint';
  const bits = [];
  if (spec.unit) bits.push(spec.unit);
  bits.push(isRestart(spec) ? 'restart' : 'live');
  if (cal && cal.has_range) {
    bits.push('ref ' + fix(cal.reference_min, 2) + ' to ' + fix(cal.reference_max, 2));
  }
  meta.textContent = bits.join(' - ');
  label.appendChild(meta);

  const current = state.values[spec.key];
  const currentNum = Number(current != null ? current : spec.default);

  if (cal && cal.has_range && Number(spec.max) > Number(spec.min)) {
    const min = Number(spec.min);
    const max = Number(spec.max);
    const span = max - min;
    const lowPct = Math.max(0, Math.min(100, ((Number(cal.reference_min) - min) / span) * 100));
    const highPct = Math.max(lowPct, Math.min(100, ((Number(cal.reference_max) - min) / span) * 100));
    const curPct = Math.max(0, Math.min(100, ((currentNum - min) / span) * 100));
    const inRange = currentNum >= Number(cal.reference_min) && currentNum <= Number(cal.reference_max);

    const band = document.createElement('div');
    band.className = 'param-range-band';
    band.title = 'Reference range ' + fix(cal.reference_min, 2) + ' to ' + fix(cal.reference_max, 2) + ' within bounds ' + fix(min, 2) + ' to ' + fix(max, 2);
    const fill = document.createElement('span');
    fill.className = 'param-range-fill';
    fill.style.left = lowPct.toFixed(1) + '%';
    fill.style.width = Math.max(2, highPct - lowPct).toFixed(1) + '%';
    const marker = document.createElement('span');
    marker.className = 'param-range-marker' + (inRange ? '' : ' is-outside');
    marker.style.left = curPct.toFixed(1) + '%';
    band.appendChild(fill);
    band.appendChild(marker);
    label.appendChild(band);
  }

  const input = document.createElement('input');
  input.type = 'number';
  input.id = 'p-' + spec.key;
  input.className = 'param-input';
  input.dataset.key = spec.key;
  input.min = String(spec.min);
  input.max = String(spec.max);
  input.step = String(spec.step || 0.01);
  input.value = String(current != null ? current : spec.default);
  input.addEventListener('input', () => {
    const v = parseFloat(input.value);
    if (Number.isFinite(v)) state.values[spec.key] = v;
  });

  row.appendChild(label);
  row.appendChild(input);
  return row;
}

function syncEvidenceFilterOptions() {
  const sel = $('param-evidence-filter');
  if (!sel || !Array.isArray(state.calibration) || state.calibration.length === 0) return;
  const classes = [...new Set(state.calibration.map((e) => e && e.evidence_class).filter(Boolean))].sort();
  if (classes.length === 0) return;
  const prev = state.paramEvidence || 'all';
  sel.textContent = '';
  const allOpt = document.createElement('option');
  allOpt.value = 'all';
  allOpt.textContent = 'All evidence classes';
  sel.appendChild(allOpt);
  for (const cls of classes) {
    const opt = document.createElement('option');
    opt.value = cls;
    opt.textContent = cls.replace(/_/g, ' ');
    sel.appendChild(opt);
  }
  state.paramEvidence = classes.includes(prev) ? prev : 'all';
  sel.value = state.paramEvidence;
}

export function buildParams() {
  const root = $('params');
  if (!root) return;
  syncEvidenceFilterOptions();
  root.textContent = '';
  if (state.specs.length === 0) {
    setText($('param-count'), '');
    setStatus('params-state', 'No parameters reported.', 'error');
    return;
  }

  const query = (state.paramSearch || '').trim().toLowerCase();
  const evFilter = state.paramEvidence || 'all';
  const calByKey = calibrationMap();

  const filtered = state.specs.filter((spec) => {
    const cal = calByKey.get(spec.key);
    if (evFilter !== 'all') {
      const cls = cal && cal.evidence_class ? cal.evidence_class : '';
      if (cls !== evFilter) return false;
    }
    if (query) {
      const hay = [
        spec.label || '',
        spec.key || '',
        spec.unit || '',
        spec.section || '',
        spec.group || '',
      ].join(' ').toLowerCase();
      if (!hay.includes(query)) return false;
    }
    return true;
  });

  setText($('param-count'), filtered.length + ' / ' + state.specs.length + ' parameters');

  if (filtered.length === 0) {
    const empty = document.createElement('p');
    empty.className = 'hint empty-state';
    empty.textContent = 'No parameters match the current filter.';
    root.appendChild(empty);
    return;
  }

  const groups = new Map();
  filtered.forEach((spec) => {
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
    specs.forEach((spec) => fieldset.appendChild(paramRow(spec, calByKey.get(spec.key))));
    root.appendChild(fieldset);
  });
}

export function collectParams() {
  const out = Object.assign({}, state.values);
  document.querySelectorAll('.param-input').forEach((inp) => {
    const v = parseFloat(inp.value);
    if (Number.isFinite(v)) out[inp.dataset.key] = v;
  });
  return out;
}

export function defaultParams() {
  const out = {};
  state.specs.forEach((spec) => {
    out[spec.key] = spec.default;
  });
  return out;
}

export async function applyParams(values, statusId, okMsg) {
  try {
    const res = await postJSON('/api/params', { params: values });
    if (res.values) state.values = res.values;
    if (state.values.nmj_survival_threshold != null) {
      state.threshold = Number(state.values.nmj_survival_threshold);
    }
    if (res.status) hooks.applyStatus(res.status);
    syncQuickControls();
    hooks.updateThresholdLabels();
    hooks.renderCalibration();
    setStatus(statusId, okMsg || 'Applied.', 'ok');
    return true;
  } catch (e) {
    setStatus(statusId, 'Apply failed: ' + e.message, 'error');
    return false;
  }
}

export async function loadParams() {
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
    hooks.updateThresholdLabels();
    setStatus('params-state', '', null);
  } catch (e) {
    setStatus('params-state', 'Parameters unavailable: ' + e.message, 'error');
  }
}

export function updatePresetDesc() {
  const sel = $('preset-select');
  const desc = $('preset-desc');
  if (!sel || !desc) return;
  const preset = state.presets.find((p) => p.name === sel.value);
  desc.textContent = preset ? preset.description : '';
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

export async function loadPresets() {
  try {
    const data = await getJSON('/api/presets');
    state.presets = data.presets || [];
    buildPresetSelect();
  } catch (e) {
    setStatus('params-state', 'Presets unavailable: ' + e.message, 'error');
  }
}

export async function applyPreset() {
  const sel = $('preset-select');
  if (!sel || !sel.value) return;
  try {
    const res = await postJSON('/api/presets/' + encodeURIComponent(sel.value), {});
    if (res.values) state.values = res.values;
    if (state.values.nmj_survival_threshold != null) {
      state.threshold = Number(state.values.nmj_survival_threshold);
    }
    if (res.status) hooks.applyStatus(res.status);
    buildParams();
    syncQuickControls();
    hooks.updateThresholdLabels();
    hooks.renderCalibration();
    const preset = state.presets.find((p) => p.name === sel.value);
    setStatus('params-state', 'Preset applied: ' + (preset ? preset.label : sel.value) + '.', 'ok');
  } catch (e) {
    setStatus('params-state', 'Preset failed: ' + e.message, 'error');
  }
}

export function loadConfig() {
  if (state.specs.length === 0) loadParams();
  if (state.presets.length === 0) loadPresets();
}

export function exportPreset() {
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

export async function importPreset(file) {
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

export function initParamFilters() {
  const search = $('param-search');
  const evSel = $('param-evidence-filter');
  if (search) {
    search.addEventListener('input', () => {
      state.paramSearch = search.value || '';
      buildParams();
    });
  }
  if (evSel) {
    evSel.addEventListener('change', () => {
      state.paramEvidence = evSel.value || 'all';
      buildParams();
    });
  }
}

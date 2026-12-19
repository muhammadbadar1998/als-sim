export const $ = (id) => document.getElementById(id);

export const RUN_KIND_SWEEP = 'sweep';
export const RUN_KIND_COMPARISON = 'comparison';
export const RUN_KIND_ABLATION = 'ablation';

export const state = {
  tab: 'live',
  explore: 'sweep',
  guide: 'about',
  theme: 'dark',
  paramSearch: '',
  paramEvidence: 'all',
  status: null,
  telemetry: null,
  geometry: { lanes: 8, bins: 400 },
  kymo: [],
  maxKymo: 600,
  follow: true,
  scrub: 0,
  lastStep: -1,
  history: [],
  series: { atp: [], integrity: [], jam: [] },
  pinnedSeries: null,
  hoverBin: -1,
  hoverLane: -1,
  chartHoverIdx: -1,
  profLog: false,
  profileLayers: { atp: true, pcr: true, stress: true, broken: true, ca: true, ros: true },
  markers: [],
  microPos: 0,
  microSpan: 200,
  selectedCargoId: -1,
  labTool: 'inspect',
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
  scorecardByID: {},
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

// hooks holds cross-module callbacks wired during init so feature modules stay acyclic.
export const hooks = {
  selectTab: () => {},
  renderAll: () => {},
  renderCharts: () => {},
  renderHeatmap: () => {},
  renderHeatData: () => {},
  renderBoundaryBody: () => {},
  setSweepBusy: () => {},
  subscribeSweep: () => {},
  drawEDADistribution: () => {},
  drawPCrHeatmap: () => {},
  drawScopeHeatmap: () => {},
  renderRepro: () => {},
  renderCalibration: () => {},
  loadParams: async () => {},
  loadConfig: () => {},
  buildParams: () => {},
  syncQuickControls: () => {},
  applyParams: async () => false,
  updateThresholdLabels: () => {},
  loadRuns: async () => {},
  loadValidation: async () => {},
  loadExplore: async () => {},
  loadWork: async () => {},
  applyExploreGroup: () => {},
  setDemoBusy: () => {},
  subscribeDemo: () => {},
  clearCompare: () => {},
  control: async () => {},
  applyStatus: () => {},
  applyTelemetry: () => {},
  resetView: () => {},
  refreshHistory: async () => {},
  renderEDA: () => {},
  setEDALinks: () => {},
  closeEDAStream: () => {},
  subscribeEDA: () => {},
  refreshMicroscope: () => {},
  applyTwinState: () => {},
};

export function fix(v, d) {
  const n = Number(v);
  return Number.isFinite(n) ? n.toFixed(d) : (0).toFixed(d);
}

export function setText(el, text) {
  if (el) el.textContent = text;
}

export function setStatus(id, text, kind) {
  const el = $(id);
  if (!el) return;
  el.textContent = text;
  el.classList.remove('is-error', 'is-ok');
  if (kind) el.classList.add('is-' + kind);
}

export function emptyBody(bodyId, cols, text) {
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

export function shortHash(h) {
  return h ? h.slice(0, 12) : '-';
}

export function setTableHead(id, labels) {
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

export function downloadText(name, text, type) {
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

export async function getJSON(url) {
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

export async function postJSON(url, body) {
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

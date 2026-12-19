import { $, getJSON, hooks, setStatus, setText, state } from './state.js';
import { initTheme } from './theme.js';
import { initShortcuts } from './shortcuts.js';
import {
  applyStatus,
  applyTelemetry,
  connectStream,
  control,
  initControls,
  initQuickControls,
  initSpatialInspect,
  loadInitial,
  refreshHistory,
  renderAll,
  renderCharts,
  resetView,
} from './live.js';
import {
  DEMO_STEPS,
  cancelDemo,
  clearCompare,
  downloadCompareCSV,
  renderCompareTable,
  renderPairedEffects,
  resetDemo,
  runComparison,
  runGuidedStep,
  runOneScenario,
  runPhaseMap,
  runValidationComparison,
  setDemoBusy,
  setDemoStep,
  startGuidedDemo,
  subscribeDemo,
  updateTakeaway,
} from './demo.js';
import {
  applyParams,
  applyPreset,
  buildParams,
  collectParams,
  defaultParams,
  exportPreset,
  importPreset,
  initParamFilters,
  loadConfig,
  loadParams,
  syncQuickControls,
  updatePresetDesc,
} from './params.js';
import {
  cancelSweep,
  initHeatmapInspect,
  renderBoundaryBody,
  renderHeatData,
  renderHeatmap,
  setHeatMode,
  setSweepBusy,
  startSweep,
  subscribeSweep,
  updateThresholdLabels,
} from './sweep.js';
import {
  downloadValidationReport,
  loadValidation,
  refreshValidation,
  renderCalibration,
  renderRepro,
  runAutoCalibrate,
  runScorecard,
} from './validation.js';
import { applyTwinState, initMicroscope, refreshMicroscope } from './microscope.js';
import { initDiscovery } from './discovery.js';
import {
  applyExploreGroup,
  cancelAblation,
  cancelGlobalSensitivity,
  cancelPanelJob,
  cancelSensitivity,
  cancelSobolSensitivity,
  closeEDAStream,
  drawEDADistribution,
  drawPCrHeatmap,
  drawScopeHeatmap,
  exploreFromHash,
  initExploreChips,
  loadExplore,
  renderConfirmation,
  renderEDA,
  renderGlobalSensitivity,
  renderGlycolysis,
  renderJobs,
  renderSensitivity,
  renderSobol,
  resumeActiveDemo,
  setEDALinks,
  startAblation,
  startConfirmation,
  startGlobalSensitivity,
  startGlycolysis,
  startHorizon,
  startPCrGrid,
  startScope,
  startSensitivity,
  startSobolSensitivity,
  subscribeEDA,
} from './explore.js';
import {
  compareRuns,
  deleteRun,
  loadRuns,
  renderCompareSelect,
  renderRunDetail,
  replayRun,
  useRunInValidation,
} from './runs.js';
import { applyGuideGroup, initGuideChips, loadWork, setupAboutToggle } from './guide.js';
import { initAcademy, openAcademy } from './academy.js';

export function selectTab(name) {
  state.tab = name;
  document.querySelectorAll('.tab').forEach((b) => {
    const on = b.dataset.tab === name;
    b.setAttribute('aria-selected', on ? 'true' : 'false');
    b.classList.toggle('is-active', on);
  });
  document.querySelectorAll('.tabpanel').forEach((p) => {
    p.classList.toggle('hidden', p.id !== 'tab-' + name);
  });
  if (name === 'experiments') loadExplore();
  if (name === 'params') {
    loadConfig();
    loadValidation();
  }
  if (name === 'runs') loadRuns();
  if (name === 'guide' && state.guide === 'engineering' && !state.work) loadWork();
}

function initTabs() {
  document.querySelectorAll('.tab').forEach((btn) => {
    btn.addEventListener('click', () => selectTab(btn.dataset.tab));
  });
}

function wireHooks() {
  Object.assign(hooks, {
    selectTab,
    renderAll,
    renderCharts,
    renderHeatmap,
    renderHeatData,
    renderBoundaryBody,
    setSweepBusy,
    subscribeSweep,
    drawEDADistribution,
    drawPCrHeatmap,
    drawScopeHeatmap,
    renderRepro,
    renderCalibration,
    loadParams,
    loadConfig,
    buildParams,
    syncQuickControls,
    applyParams,
    updateThresholdLabels,
    loadRuns,
    loadValidation,
    loadExplore,
    loadWork,
    applyExploreGroup,
    applyGuideGroup,
    setDemoBusy,
    subscribeDemo,
    clearCompare,
    renderCompareTable,
    renderPairedEffects,
    updateTakeaway,
    control,
    applyStatus,
    applyTelemetry,
    resetView,
    refreshHistory,
    renderEDA,
    setEDALinks,
    closeEDAStream,
    subscribeEDA,
    refreshMicroscope,
    applyTwinState,
  });
}

function init() {
  wireHooks();
  initTheme();
  initTabs();
  initExploreChips();
  initGuideChips();
  initAcademy();
  initShortcuts();
  if ($('btn-open-academy')) {
    $('btn-open-academy').addEventListener('click', openAcademy);
  }
  initControls();
  initQuickControls();
  initSpatialInspect();
  initMicroscope();
  initDiscovery();
  initHeatmapInspect();
  initParamFilters();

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
  if ($('btn-auto-calibrate')) {
    $('btn-auto-calibrate').addEventListener('click', () => runAutoCalibrate(false));
  }
  if ($('btn-auto-calibrate-apply')) {
    $('btn-auto-calibrate-apply').addEventListener('click', () => runAutoCalibrate(true));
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

  selectTab(exploreFromHash() ? 'experiments' : 'live');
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

import { $, hooks, state } from './state.js';

const THEME_KEY = 'als-theme';

export function canvasPalette() {
  if (state.theme === 'light') {
    return {
      light: true,
      bg: '#f8fafc',
      axis: '#cbd5e1',
      ink: '#0f172a',
      muted: '#475569',
      guide: 'rgba(15, 23, 42, 0.45)',
      crosshair: 'rgba(15, 23, 42, 0.75)',
      pin: 'rgba(71, 85, 105, 0.65)',
      cellBadgeBg: 'rgba(15, 23, 42, 0.84)',
      cellBadgeInk: '#f8fafc',
      cellStroke: 'rgba(15, 23, 42, 0.22)',
      brokenBg: '#fee2e2',
      brokenEdge: '#dc2626',
      pcrInk: '#0f172a',
      scopeInk: '#0f172a',
      atpLine: '#0f766e',
      intLine: '#0284c7',
      jamLine: '#b45309',
    };
  }
  return {
    light: false,
    bg: '#0b0e11',
    axis: '#20272e',
    ink: '#e7ebef',
    muted: '#a7b3bf',
    guide: 'rgba(231, 235, 239, 0.45)',
    crosshair: 'rgba(231, 235, 239, 0.75)',
    pin: 'rgba(167, 179, 191, 0.55)',
    cellBadgeBg: 'rgba(11, 14, 17, 0.78)',
    cellBadgeInk: '#f2f5f7',
    cellStroke: 'rgba(11, 14, 17, 0.35)',
    brokenBg: '#471522',
    brokenEdge: '#ff3b5c',
    pcrInk: '#0b0e11',
    scopeInk: '#e7ebef',
    atpLine: '#46c99a',
    intLine: '#7fb2e5',
    jamLine: '#d9a441',
  };
}

export function applyTheme(mode) {
  const next = mode === 'light' ? 'light' : 'dark';
  state.theme = next;
  if (next === 'light') {
    document.documentElement.dataset.theme = 'light';
  } else {
    delete document.documentElement.dataset.theme;
  }
  const btn = $('btn-theme');
  if (btn) {
    btn.textContent = next === 'light' ? 'Dark mode' : 'Light mode';
    btn.setAttribute('aria-pressed', next === 'light' ? 'true' : 'false');
  }
  try {
    localStorage.setItem(THEME_KEY, next);
  } catch (e) {
    /* ignore storage errors in restricted browsers */
  }
  hooks.renderAll();
  if (state.sweep && state.sweep.result) {
    hooks.renderHeatmap(state.sweep.result);
  }
  hooks.drawEDADistribution();
  hooks.drawPCrHeatmap();
  hooks.drawScopeHeatmap();
}

export function toggleTheme() {
  applyTheme(state.theme === 'light' ? 'dark' : 'light');
}

export function initTheme() {
  let saved = 'dark';
  try {
    const raw = localStorage.getItem(THEME_KEY);
    if (raw === 'light' || raw === 'dark') saved = raw;
  } catch (e) {
    /* default dark */
  }
  applyTheme(saved);
  const btn = $('btn-theme');
  if (btn) btn.addEventListener('click', toggleTheme);
}

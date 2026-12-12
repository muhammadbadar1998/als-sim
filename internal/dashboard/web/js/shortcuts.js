import { $, hooks, state } from './state.js';

const WORKSPACE_ORDER = ['live', 'experiments', 'params', 'runs', 'guide'];

function isEditableTarget(el) {
  if (!el) return false;
  const tag = el.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true;
  return !!el.isContentEditable;
}

function toggleShortcutsDialog(forceOpen) {
  const dlg = $('shortcuts-dialog');
  if (!dlg) return;
  const isOpen = !!dlg.open;
  const next = forceOpen != null ? !!forceOpen : !isOpen;
  if (next && !isOpen) {
    if (typeof dlg.showModal === 'function') dlg.showModal();
    else dlg.setAttribute('open', '');
  } else if (!next && isOpen) {
    if (typeof dlg.close === 'function') dlg.close();
    else dlg.removeAttribute('open');
  }
}

export function initShortcuts() {
  const btn = $('btn-shortcuts');
  const closeBtn = $('btn-shortcuts-close');
  const dlg = $('shortcuts-dialog');
  if (btn) btn.addEventListener('click', () => toggleShortcutsDialog(true));
  if (closeBtn) closeBtn.addEventListener('click', () => toggleShortcutsDialog(false));
  if (dlg) {
    dlg.addEventListener('click', (ev) => {
      if (ev.target === dlg) toggleShortcutsDialog(false);
    });
  }

  document.addEventListener('keydown', (ev) => {
    if (ev.metaKey || ev.ctrlKey || ev.altKey) return;
    if (isEditableTarget(ev.target)) return;

    if (ev.key === '?') {
      ev.preventDefault();
      toggleShortcutsDialog();
      return;
    }

    if (dlg && dlg.open) return;

    if (ev.key === ' ') {
      const tag = ev.target && ev.target.tagName;
      if (tag === 'BUTTON' || tag === 'A' || tag === 'SUMMARY') return;
      ev.preventDefault();
      const playing = state.status && state.status.playing;
      hooks.control(playing ? 'pause' : 'play');
      return;
    }

    if (ev.key === '.') {
      ev.preventDefault();
      hooks.control('step', { seconds: 0.1 });
      return;
    }

    if (ev.key === 'r' || ev.key === 'R') {
      ev.preventDefault();
      hooks.control('reset');
      return;
    }

    const num = Number(ev.key);
    if (ev.key.length === 1 && num >= 1 && num <= WORKSPACE_ORDER.length) {
      ev.preventDefault();
      hooks.selectTab(WORKSPACE_ORDER[num - 1]);
    }
  });
}

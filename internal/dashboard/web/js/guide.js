import { $, getJSON, setStatus, state } from './state.js';

const GUIDE_GROUPS = ['about', 'academy', 'engineering'];

export function applyGuideGroup(name) {
  if (!GUIDE_GROUPS.includes(name)) name = 'about';
  state.guide = name;
  document.querySelectorAll('.guide-group').forEach((g) => {
    g.hidden = g.dataset.guideGroup !== name;
  });
  document.querySelectorAll('[data-guide]').forEach((b) => {
    b.setAttribute('aria-pressed', b.dataset.guide === name ? 'true' : 'false');
  });
  if (name === 'engineering' && !state.work) {
    loadWork();
  }
}

export function initGuideChips() {
  document.querySelectorAll('[data-guide]').forEach((b) => {
    b.addEventListener('click', () => applyGuideGroup(b.dataset.guide));
  });
  applyGuideGroup(state.guide);
}

export function setupAboutToggle() {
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

export async function loadWork() {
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

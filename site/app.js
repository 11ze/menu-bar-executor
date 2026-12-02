'use strict';

/* ==========================================================================
   1. 示例数据
   ========================================================================== */

const clone = value => JSON.parse(JSON.stringify(value));

const seedCommands = [
  {id:1, name:'当前 IP 地址', command:'ipconfig getifaddr en0', group:'状态速览', auto:true, direct:true, notify:false, hidden:false, output:'192.168.31.108', tag:'自动'},
  {id:2, name:'查看 Git 分支', command:'git branch --show-current', group:'状态速览', auto:true, direct:false, notify:false, hidden:false, directory:'~/Developer/menu-bar-executor', output:'main', tag:'自动'},
  {id:3, name:'启动 Docker 服务', command:'open -a Docker', group:'开发工具', auto:false, direct:true, notify:true, hidden:false, output:'', tag:'通知'},
  {id:4, name:'启动本地开发环境', command:'cd ~/Developer/workspace && docker compose up -d', group:'开发工具', auto:false, direct:false, notify:true, hidden:false, directory:'~/Developer/workspace', output:'Container workspace-db  Started\nContainer workspace-app  Started', tag:'通知'},
  {id:5, name:'清理 Xcode 缓存', command:'rm -rf ~/Library/Developer/Xcode/DerivedData/*', group:'开发工具', auto:false, direct:true, notify:true, hidden:false, output:'', tag:'直接'},
  {id:6, name:'显示隐藏文件', command:'defaults write com.apple.finder AppleShowAllFiles -bool true\nkillall Finder', group:'日常操作', auto:false, direct:true, notify:true, hidden:false, output:'', tag:'通知'},
  {id:7, name:'刷新 DNS 缓存', command:'sudo dscacheutil -flushcache', group:'日常操作', auto:false, direct:true, notify:true, hidden:false, output:'sudo: a terminal is required to read the password', failed:true, tag:'直接'}
];

const seedRecords = [
  {id:101, name:'启动本地开发环境', command:'cd ~/Developer/workspace && docker compose up -d', success:true, group:'开发工具', day:'今天', time:'今天 10:42:08', mode:'手动执行', output:'Container workspace-db  Started\nContainer workspace-app  Started'},
  {id:102, name:'刷新 DNS 缓存', command:'sudo dscacheutil -flushcache', success:false, group:'日常操作', day:'今天', time:'今天 10:38:51', mode:'手动执行', output:'sudo: a terminal is required to read the password'},
  {id:103, name:'启动 Docker 服务', command:'open -a Docker', success:true, group:'开发工具', day:'今天', time:'今天 10:37:22', mode:'手动执行', output:''},
  {id:104, name:'显示隐藏文件', command:'defaults write com.apple.finder AppleShowAllFiles -bool true\nkillall Finder', success:true, group:'日常操作', day:'今天', time:'今天 09:18:04', mode:'手动执行', output:''},
  {id:105, name:'打开下载文件夹', command:'open ~/Downloads', success:true, group:'日常操作', day:'昨天', time:'昨天 18:06:34', mode:'手动执行', output:''},
  {id:106, name:'查看 Git 分支', command:'git branch --show-current', success:true, group:'状态速览', day:'昨天', time:'昨天 17:52:10', mode:'手动执行', output:'main'}
];

const seedGroupOrder = ['状态速览', '开发工具', '日常操作'];
const seedSettings = {launch:true, updates:true, input:'不切换', shortcut:'⌃⌥Space'};

const state = {
  commands: clone(seedCommands),
  records: clone(seedRecords),
  groupOrder: [...seedGroupOrder],
  hiddenGroups: new Set(),
  hideUngrouped: false,
  route: 'commands',
  filter: {kind:'all', group:''},
  selectedId: 1,
  inspectorDirty: false,
  creating: false,
  query: '',
  renamingGroup: null,
  panelOpen: true,
  panelQuery: '',
  panelActive: 0,
  metaHeld: false,
  historyQuery: '',
  onlyFailed: false,
  selectedRecord: 101,
  listWidth: 360,
  settings: {...seedSettings},
  confirmAction: null
};

/* ==========================================================================
   2. 文本匹配、高亮与图标
   ========================================================================== */

const PINYIN_MAP = {当:'dang', 前:'qian', 地:'di', 址:'zhi', 查:'cha', 看:'kan', 分:'fen', 支:'zhi', 启:'qi', 动:'dong', 服:'fu', 务:'wu', 本:'ben', 开:'kai', 发:'fa', 环:'huan', 境:'jing', 清:'qing', 理:'li', 缓:'huan', 存:'cun', 显:'xian', 示:'shi', 隐:'yin', 藏:'cang', 文:'wen', 件:'jian', 刷:'shua', 新:'xin', 打:'da', 下:'xia', 载:'zai', 夹:'jia', 副:'fu'};

const SEARCH_SVG = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/></svg>';
const SEARCH_SMALL_SVG = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/></svg>';
const PLUS_SVG = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>';
const PLUS_SMALL_SVG = '<svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>';

const TERMINAL_ICON = '<span class="nav-icon" aria-hidden="true">›_</span>';
const CLOCK_ICON = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><circle cx="12" cy="12" r="8"/><path d="M12 7v5l3 2"/></svg>';
const SLIDERS_ICON = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/></svg>';
const EYE_OFF_SVG = '<svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/></svg>';
const CHEVRON_SVG = '<svg width="8" height="8" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>';
const PLAY_SVG = '<svg width="9" height="9" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M7 4v16l13-8z"/></svg>';
const COPY_SVG = '<svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>';
const RERUN_SVG = '<svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/></svg>';
const SUN_SVG = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/></svg>';
const MOON_SVG = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>';
const TRAFFIC = '<span class="traffic" aria-hidden="true"><i></i><i></i><i></i></span>';

function matchNameIndices(text, rawQuery) {
  const trimmed = rawQuery.trim();
  if (!trimmed) return [];
  const low = text.toLocaleLowerCase();
  const qLow = trimmed.toLocaleLowerCase();
  const direct = low.indexOf(qLow);
  if (direct >= 0) return Array.from({length: trimmed.length}, (_, i) => direct + i);
  const q = qLow.replace(/\s+/g, '');
  if (!q) return null;
  const chars = [...text];
  const tokens = chars.map(ch => ({low: ch.toLocaleLowerCase(), py: PINYIN_MAP[ch] || ''}));
  const memo = new Map();
  const solve = (i, j, mode) => {
    if (j === q.length) return {score: 0, ids: []};
    if (i === tokens.length) return null;
    const key = i + ',' + j + ',' + mode;
    if (memo.has(key)) return memo.get(key);
    let best = null;
    const token = tokens[i];
    const opts = [];
    if (q[j] === token.low) opts.push([1, true]);
    if (token.py) {
      let k = 0;
      while (k < token.py.length && j + k < q.length && q[j + k] === token.py[k]) k++;
      for (let len = k; len >= 1; len--) {
        if (!opts.some(option => option[0] === len)) opts.push([len, false]);
      }
    }
    for (const [len, literal] of opts) {
      const rest = solve(i + 1, j + len, 1);
      if (!rest) continue;
      const score = rest.score + 10 + (literal ? 12 : 0) + (mode === 1 ? 28 : 0) + (token.py && len === token.py.length ? 6 : 0);
      const candidate = {score, ids: [i, ...rest.ids]};
      if (!best || candidate.score > best.score) best = candidate;
    }
    const skip = solve(i + 1, j, mode === 0 ? 0 : 2);
    if (skip) {
      const candidate = {score: skip.score - (mode === 0 ? 0 : 4), ids: skip.ids};
      if (!best || candidate.score > best.score) best = candidate;
    }
    memo.set(key, best);
    return best;
  };
  const result = solve(0, 0, 0);
  return result ? result.ids : null;
}

function matchesName(text, rawQuery) {
  return matchNameIndices(text, rawQuery) !== null;
}

function highlightName(text, rawQuery) {
  const ids = matchNameIndices(text, rawQuery);
  if (!ids || !ids.length) return escapeHTML(text);
  const set = new Set(ids);
  const chars = [...text];
  let output = '';
  let inMark = false;
  for (let i = 0; i < chars.length; i++) {
    const marked = set.has(i);
    if (marked && !inMark) {
      output += '<mark class="hl">';
      inMark = true;
    } else if (!marked && inMark) {
      output += '</mark>';
      inMark = false;
    }
    output += escapeHTML(chars[i]);
  }
  return inMark ? output + '</mark>' : output;
}

function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, char => ({'&':'&amp;', '<':'&lt;', '>':'&gt;', '"':'&quot;', "'":'&#39;'}[char]));
}

function escapeAttr(value) {
  return escapeHTML(value).replace(/`/g, '&#96;');
}

function shorten(text, length) {
  const flat = String(text ?? '').replace(/\s+/g, ' ').trim();
  return flat.length > length ? flat.slice(0, length) + '…' : flat;
}

/* ==========================================================================
   3. 基础状态与主题
   ========================================================================== */

const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];

let toastTimer = 0;
let composingInput = null;

function showToast(message) {
  const toast = $('#toast');
  if (!toast) return;
  toast.textContent = message;
  toast.classList.add('is-visible');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.remove('is-visible'), 2600);
}

function markDirty() {
  $('#reset-demo')?.classList.add('is-dirty');
}

function setTheme(theme, announce = false) {
  document.documentElement.dataset.theme = theme;
  const button = $('#theme-toggle');
  if (button) {
    const icon = $('.theme-icon', button);
    const label = $('.theme-label', button);
    if (icon) icon.innerHTML = theme === 'dark' ? SUN_SVG : MOON_SVG;
    if (label) label.textContent = theme === 'dark' ? '浅色' : '深色';
    button.setAttribute('aria-label', theme === 'dark' ? '切换到浅色' : '切换到深色');
  }
  if (announce) showToast(theme === 'dark' ? '已切换到深色' : '已切换到浅色');
}

function updateClock() {
  const clock = $('#mb-clock');
  if (!clock) return;
  const now = new Date();
  clock.textContent = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`;
}

function formatClock() {
  const now = new Date();
  return `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}:${String(now.getSeconds()).padStart(2, '0')}`;
}

function nextId() {
  return Date.now() + Math.floor(Math.random() * 1000);
}

function metaActive() {
  return state.metaHeld;
}

function updateMetaUI() {
  const palette = $('#win-palette .palette');
  if (palette) palette.classList.toggle('meta-held', metaActive());
}

function updateStageToggle() {
  const button = $('.stage-btn');
  if (button) button.textContent = state.panelOpen ? '隐藏面板' : '呼出面板';
}

function panelFocusContext() {
  const active = document.activeElement;
  if (!active || active === document.body || active === document.documentElement) return true;
  return !!active.closest?.('#win-palette');
}

function copyText(text) {
  if (!text) {
    showToast('没有可复制的内容');
    return;
  }
  if (navigator.clipboard?.writeText) {
    try {
      navigator.clipboard.writeText(text).then(() => showToast('已复制')).catch(() => showToast('浏览器未允许复制，请选择文字复制'));
    } catch {
      showToast('浏览器未允许复制，请选择文字复制');
    }
    return;
  }
  showToast('浏览器未允许复制，请选择文字复制');
}

/* ==========================================================================
   4. 分组与过滤
   ========================================================================== */

function orderedGroups() {
  const seen = new Set();
  const ordered = [];
  for (const group of state.groupOrder) {
    if (group && !seen.has(group)) {
      seen.add(group);
      ordered.push(group);
    }
  }
  for (const command of state.commands) {
    if (command.group && !seen.has(command.group)) {
      seen.add(command.group);
      ordered.push(command.group);
    }
  }
  return ordered;
}

function allGroupKeys() {
  return [...orderedGroups(), ''];
}

function isGroupHidden(group) {
  return group === '' ? state.hideUngrouped : state.hiddenGroups.has(group);
}

function isCommandHidden(command) {
  return !!command.hidden || isGroupHidden(command.group || '');
}

function groupLabel(group) {
  return group || '未分组';
}

function commandsInGroup(group) {
  return state.commands.filter(command => (command.group || '') === group);
}

function pruneHiddenGroups() {
  const valid = new Set(orderedGroups());
  for (const group of [...state.hiddenGroups]) {
    if (!valid.has(group)) state.hiddenGroups.delete(group);
  }
}

function deriveTag(command) {
  if (command.auto) return '自动';
  if (command.notify) return '通知';
  if (command.direct) return '直接';
  return '手动';
}

function displayTag(command) {
  return command.tag || deriveTag(command);
}

function filteredCommands() {
  if (state.query.trim()) return state.commands.filter(command => matchesName(command.name, state.query));
  if (state.filter.kind === 'group') return state.commands.filter(command => (command.group || '') === state.filter.group);
  return state.commands;
}

function groupedCommands(list) {
  return allGroupKeys()
    .map(group => ({group, items: list.filter(command => (command.group || '') === group)}))
    .filter(entry => entry.items.length > 0);
}

function ensureSelectedCommand() {
  if (state.creating) return;
  if (!state.commands.some(command => command.id === state.selectedId)) {
    state.selectedId = state.commands[0]?.id ?? null;
  }
}

function ensureSelectionInFilter() {
  const list = filteredCommands();
  if (!list.length) {
    if (!state.query.trim()) state.selectedId = null;
    return;
  }
  if (!list.some(command => command.id === state.selectedId)) {
    state.selectedId = list[0].id;
  }
}

function ensureRecordSelection() {
  const list = historyRecords();
  if (!list.some(record => record.id === state.selectedRecord)) {
    state.selectedRecord = list[0]?.id ?? null;
  }
}

/* ==========================================================================
   5. 命令面板
   ========================================================================== */

function panelCommands() {
  const visible = state.commands.filter(command => !isCommandHidden(command));
  const query = state.panelQuery.trim();
  return query ? visible.filter(command => matchesName(command.name, query)) : visible;
}

function paletteRow(command, index) {
  const active = index === state.panelActive;
  let result = '';
  if (command.auto) {
    const text = command.output ? shorten(command.output, 42) : '无输出';
    if (command.output) {
      result = `<button type="button" class="palette-result" data-panel-result="${command.id}" aria-label="查看${escapeAttr(command.name)}的结果" title="查看结果"><i class="dot${command.failed ? ' failed' : ''}"></i><span>${escapeHTML(text)}</span></button>`;
    } else {
      result = `<span class="palette-result"><i class="dot"></i><span>${escapeHTML(text)}</span></span>`;
    }
  }
  const kbd = index < 9 ? `<kbd class="palette-kbd" aria-hidden="true">⌘${index + 1}</kbd>` : '';
  return `<div class="palette-row${active ? ' is-active' : ''}" data-panel-index="${index}" data-command-id="${command.id}">
    <button type="button" class="palette-exec" data-execute="${command.id}"><span class="palette-name">${highlightName(command.name, state.panelQuery)}</span></button>
    ${result}${kbd}
  </div>`;
}

function paletteListMarkup() {
  const list = panelCommands();
  if (!list.length) {
    if (!state.commands.length) {
      return '<div class="palette-empty"><strong>还没有命令</strong><span>先在命令库添加一条常用命令。</span><button type="button" data-route="commands" data-filter-kind="all">打开命令库</button></div>';
    }
    if (!state.commands.some(command => !isCommandHidden(command))) {
      return '<div class="palette-empty"><strong>所有命令均已隐藏</strong><span>可在命令库中恢复分组或命令。</span><button type="button" data-route="commands">打开命令库</button></div>';
    }
    return '<div class="palette-empty"><strong>没有匹配的命令</strong><span>试试其他名称，或清空搜索。</span><button type="button" data-action="clearPanelSearch">清空搜索</button></div>';
  }
  let previousGroup = null;
  let html = '';
  list.forEach((command, index) => {
    const group = command.group || '';
    if (group !== previousGroup) {
      html += `<div class="palette-group"><span>${escapeHTML(groupLabel(group))}</span></div>`;
      previousGroup = group;
    }
    html += paletteRow(command, index);
  });
  return html;
}

function panelMarkup() {
  return `<section class="palette" aria-label="命令面板" data-screen-label="命令面板">
    <div class="palette-search">${SEARCH_SVG}<input id="palette-search" type="text" placeholder="搜索命令名称或拼音" aria-label="搜索命令名称或拼音" autocomplete="off" spellcheck="false" value="${escapeAttr(state.panelQuery)}"></div>
    <div class="palette-list" id="palette-list"></div>
    <footer class="palette-foot">
      <span class="palette-help">↑↓ 选择 · ↵ 执行</span>
      <span class="palette-links"><button type="button" data-route="history">执行历史</button><button type="button" data-route="settings">设置</button></span>
    </footer>
  </section>`;
}

function renderPanelList() {
  const host = $('#palette-list');
  if (!host) return;
  const list = panelCommands();
  if (state.panelActive >= list.length) state.panelActive = Math.max(0, list.length - 1);
  host.innerHTML = paletteListMarkup();
  updatePanelSelection(false);
}

function updatePanelSelection(scroll) {
  const rows = $$('#palette-list .palette-row');
  rows.forEach((row, index) => {
    row.classList.toggle('is-active', index === state.panelActive);
    if (index === state.panelActive) row.setAttribute('aria-current', 'true');
    else row.removeAttribute('aria-current');
  });
  if (scroll) rows[state.panelActive]?.scrollIntoView({block:'nearest'});
}

function renderPanel() {
  const host = $('#win-palette');
  if (!host) return;
  if (!state.panelOpen) {
    host.innerHTML = '<div class="panel-closed"><strong>面板已收起</strong><span>按 ⌃⌥Space 或点击下方按钮呼出。</span><button type="button" data-action="togglePanel">呼出面板</button></div>';
  } else {
    host.innerHTML = panelMarkup();
    renderPanelList();
  }
  updateMetaUI();
  updateStageToggle();
}

function setPanelOpen(open, focus = true) {
  state.panelOpen = !!open;
  renderPanel();
  if (state.panelOpen && focus) requestAnimationFrame(() => $('#palette-search')?.focus());
}

function clearPanelSearch() {
  const input = $('#palette-search');
  state.panelQuery = '';
  state.panelActive = 0;
  if (input) input.value = '';
  renderPanelList();
  input?.focus();
}

/* ==========================================================================
   6. 命令库整体
   ========================================================================== */

function ensureRecordFromCommand(command) {
  const record = {
    id: nextId(),
    name: command.name,
    command: command.command,
    success: !command.failed,
    group: command.group || '',
    day: '今天',
    time: '今天 ' + formatClock(),
    mode: '手动执行',
    output: (command.output || '').slice(0, 500)
  };
  state.records.unshift(record);
  state.records = state.records.slice(0, 100);
  state.selectedRecord = record.id;
  if (state.onlyFailed && record.success) {
    state.onlyFailed = false;
    const checkbox = $('#only-failed');
    if (checkbox) checkbox.checked = false;
  }
  markDirty();
  if (state.route === 'history') {
    ensureRecordSelection();
    renderHistoryList();
    renderHistoryDetail();
  }
  return record;
}

function executeCommand(command) {
  ensureRecordFromCommand(command);
  showToast(`已模拟执行「${command.name}」`);
}

function sidebarMarkup() {
  const named = orderedGroups();
  const groupItems = named.map(group => {
    if (state.renamingGroup === group) {
      return `<div class="group-rename"><input id="group-rename-input" data-old="${escapeAttr(group)}" value="${escapeAttr(group)}" aria-label="重命名分组"></div>`;
    }
    const active = state.route === 'commands' && state.filter.kind === 'group' && state.filter.group === group;
    const hidden = isGroupHidden(group);
    return `<button type="button" class="nav-item group-nav${active ? ' is-active' : ''}${hidden ? ' is-hidden-group' : ''}" data-route="commands" data-filter-kind="group" data-group="${escapeAttr(group)}" data-group-key="${escapeAttr(group)}" aria-current="${active ? 'true' : 'false'}">
      <span class="nav-label-text">${escapeHTML(group)}</span>${hidden ? `<span class="nav-flags" title="分组已隐藏" aria-label="分组已隐藏">${EYE_OFF_SVG}</span>` : ''}
    </button>`;
  }).join('');
  const ungroupedActive = state.route === 'commands' && state.filter.kind === 'group' && state.filter.group === '';
  return `<aside class="lib-sidebar" aria-label="命令库导航">
    <button type="button" class="nav-item${state.route === 'commands' && state.filter.kind === 'all' ? ' is-active' : ''}" data-route="commands" data-filter-kind="all" aria-current="${state.route === 'commands' && state.filter.kind === 'all' ? 'true' : 'false'}">${TERMINAL_ICON}全部命令</button>
    <div class="nav-section-row"><span class="nav-label">分组</span><button type="button" class="nav-add" data-action="newGroup" aria-label="新建分组">${PLUS_SMALL_SVG}</button></div>
    <div class="nav-groups">${groupItems}</div>
    <button type="button" class="nav-item${ungroupedActive ? ' is-active' : ''}${state.hideUngrouped ? ' is-hidden-group' : ''}" data-route="commands" data-filter-kind="group" data-group="" data-group-key="__UNGROUPED__" aria-current="${ungroupedActive ? 'true' : 'false'}">
      <span class="nav-label-text">未分组</span>${state.hideUngrouped ? `<span class="nav-flags" title="未分组已隐藏" aria-label="未分组已隐藏">${EYE_OFF_SVG}</span>` : ''}
    </button>
    <div class="nav-spacer"></div>
    <button type="button" class="nav-item${state.route === 'history' ? ' is-active' : ''}" data-route="history" aria-current="${state.route === 'history' ? 'true' : 'false'}">${CLOCK_ICON}执行历史</button>
    <button type="button" class="nav-item${state.route === 'settings' ? ' is-active' : ''}" data-route="settings" aria-current="${state.route === 'settings' ? 'true' : 'false'}">${SLIDERS_ICON}设置</button>
  </aside>`;
}

function commandTitle() {
  if (state.query.trim()) return '搜索结果';
  if (state.filter.kind === 'group') return groupLabel(state.filter.group);
  return '全部命令';
}

function commandNote() {
  if (state.filter.kind === 'group' && isGroupHidden(state.filter.group)) {
    return '此分组已隐藏，组内命令不会出现在面板，自动执行已暂停。';
  }
  return '';
}

function commandRow(command) {
  const selected = !state.creating && command.id === state.selectedId;
  const hidden = isCommandHidden(command);
  return `<button type="button" class="cmd-row${selected ? ' is-selected' : ''}" data-command-id="${command.id}" aria-current="${selected ? 'true' : 'false'}">
    <span class="cmd-main">
      <span class="cmd-name">${highlightName(command.name, state.query)}</span>
    </span>
    <span class="cmd-tag${hidden ? ' is-hidden' : ''}">${hidden ? '已隐藏' : escapeHTML(displayTag(command))}</span>
  </button>`;
}

function renderCommandList() {
  const title = $('#command-list-title');
  if (title) title.textContent = commandTitle();
  const note = $('#command-list-note');
  if (note) note.textContent = commandNote();
  const host = $('#command-list');
  if (!host) return;
  const groups = groupedCommands(filteredCommands());
  if (!groups.length) {
    let titleText = '没有匹配的命令';
    let detail = '试试其他名称，或清空搜索。';
    let action = 'clearCommandSearch';
    let label = '清空搜索';
    if (!state.query.trim() && state.filter.kind === 'group') {
      titleText = `「${groupLabel(state.filter.group)}」还没有命令`;
      detail = '点击右上角添加命令。';
      action = 'addCommand';
      label = '添加命令';
    } else if (!state.query.trim() && !state.commands.length) {
      titleText = '还没有命令';
      detail = '添加一条常用命令，随时呼出执行。';
      action = 'addCommand';
      label = '添加命令';
    }
    host.innerHTML = `<div class="list-empty"><strong>${escapeHTML(titleText)}</strong><span>${escapeHTML(detail)}</span>${label ? `<button type="button" data-action="${action}">${escapeHTML(label)}</button>` : ''}</div>`;
    return;
  }
  host.innerHTML = groups.map(entry => `<div class="group-head">${escapeHTML(groupLabel(entry.group))}</div>${entry.items.map(commandRow).join('')}`).join('');
}

function commandsRouteMarkup() {
  return `<div class="route route-commands is-active">
    <section class="command-list-pane" style="--list-w:${state.listWidth}px">
      <div class="list-head"><h2 id="command-list-title">${escapeHTML(commandTitle())}</h2><button type="button" class="icon-btn" data-action="addCommand" aria-label="添加命令" title="添加命令">${PLUS_SVG}</button></div>
      <div class="list-search"><div class="searchbox">${SEARCH_SMALL_SVG}<input id="command-search" type="text" placeholder="搜索全部命令" aria-label="搜索全部命令" autocomplete="off" spellcheck="false" value="${escapeAttr(state.query)}"></div></div>
      <div class="list-columns"><span>命令</span><span>状态</span></div>
      <div class="list-note" id="command-list-note"></div>
      <div class="list-scroll" id="command-list"></div>
    </section>
    <div class="lib-splitter" id="list-splitter" role="separator" aria-orientation="vertical" aria-label="调整命令列表宽度" aria-valuemin="280" aria-valuemax="520" aria-valuenow="${state.listWidth}" tabindex="0"></div>
    <section class="inspector-pane" id="inspector"></section>
  </div>`;
}

function renderLibrary() {
  const host = $('#win-library');
  if (!host) return;
  closePopover();
  if (state.route === 'commands') {
    ensureSelectedCommand();
    ensureSelectionInFilter();
  } else if (state.route === 'history') {
    ensureRecordSelection();
  }
  host.innerHTML = `<section class="lib-window" aria-label="命令库窗口">
    <header class="lib-titlebar">${TRAFFIC}<span class="lib-title">MenuBarExecutor</span></header>
    <div class="lib-body">
      ${sidebarMarkup()}
      <div class="lib-main">
        ${state.route === 'commands' ? commandsRouteMarkup() : state.route === 'history' ? historyRouteMarkup() : settingsRouteMarkup()}
      </div>
    </div>
  </section>`;
  if (state.route === 'commands') {
    renderCommandList();
    renderInspector();
  } else if (state.route === 'history') {
    renderHistoryList();
    renderHistoryDetail();
  }
  bindLibraryChrome();
}

/* ==========================================================================
   7. 检查器
   ========================================================================== */

function emptyCommand() {
  return {
    id: null,
    name: '',
    command: '',
    group: state.filter.kind === 'group' ? state.filter.group : '',
    directory: '',
    auto: false,
    direct: false,
    notify: true,
    hidden: false,
    output: ''
  };
}

function selectedCommand() {
  return state.commands.find(command => command.id === state.selectedId) || null;
}

function isSwitchOn(form, name) {
  return form.querySelector(`[data-toggle="${name}"]`)?.getAttribute('aria-checked') === 'true';
}

function pauseHint(auto, hidden, group) {
  const groupHidden = isGroupHidden(group || '');
  if (!auto) return '命令超过 30 秒会终止。';
  if (hidden && groupHidden) return '当前命令及所属分组均已隐藏，恢复显示后才会自动执行。';
  if (hidden) return '当前命令已设为隐藏，恢复显示后才会自动执行。';
  if (groupHidden) return `所属分组「${group || '未分组'}」当前已隐藏，恢复显示后才会自动执行。`;
  return '自动执行每次打开都会运行，不计入历史、不通知。';
}

function inspectorMarkup(command) {
  const title = command.name || (state.creating ? '新建命令' : '未命名命令');
  const badge = state.creating ? '<span class="edit-badge">新建</span>' : '';
  const normalize = value => escapeAttr(value ?? '');
  const toggle = (name, checked, label, extra = '') => `<div class="switch-row"><span class="switch-label">${label}${extra ? `<small>${extra}</small>` : ''}</span><button type="button" class="switch" role="switch" aria-label="${escapeAttr(label)}" aria-checked="${checked ? 'true' : 'false'}" data-toggle="${name}"></button></div>`;
  return `<header class="inspector-head"><h2 id="inspector-title">${escapeHTML(title)}</h2>${badge}</header>
    <form class="inspector-form" id="inspector-form" autocomplete="off" novalidate>
      <label class="field"><span class="field-label">命令名称</span><input name="name" type="text" value="${normalize(command.name)}" placeholder="例如：启动 Docker 服务"></label>
      <label class="field"><span class="field-label">命令内容</span><textarea name="command" spellcheck="false" placeholder="输入 shell 命令">${escapeHTML(command.command)}</textarea></label>
      <div class="field-row">
        <div class="field group-field"><span class="field-label">分组</span><div class="combobox" id="inspector-group-combo"><input name="group" type="text" value="${normalize(command.group)}" autocomplete="off" role="combobox" aria-autocomplete="list" aria-expanded="false" aria-label="分组" placeholder="选择或输入分组"><button type="button" class="combo-toggle" data-action="toggleGroupMenu" aria-label="展开分组列表" tabindex="-1">${CHEVRON_SVG}</button></div></div>
        <div class="field dir-field"><span class="field-label">工作目录</span><div class="dir-row"><input name="directory" type="text" value="${normalize(command.directory)}" placeholder="默认工作目录"><button type="button" class="dir-pick" data-action="directory">选择…</button></div></div>
      </div>
      <div class="switch-list">
        ${toggle('auto', command.auto, '自动执行', '每次打开面板都会运行')}
        ${toggle('direct', command.direct, '直接执行', '跳过 ~/.zshrc')}
        ${toggle('notify', command.notify, '完成通知')}
        ${toggle('hidden', command.hidden, '在面板中隐藏', '自动执行同时暂停')}
      </div>
      <p class="form-hint" id="inspector-hint"></p>
    </form>
    <footer class="inspector-foot">
      <button type="button" class="foot-btn" data-action="dryRunInspector">${PLAY_SVG}试跑</button>
      <button type="button" class="foot-btn quiet" data-action="duplicateCommand">复制副本</button>
      <span class="spacer"></span>
      <button type="button" class="foot-btn quiet" data-action="cancelInspector">取消</button>
      <button type="button" class="foot-btn primary" data-action="saveInspector">保存更改</button>
    </footer>`;
}

function updateInspectorHint() {
  const form = $('#inspector-form');
  const hint = $('#inspector-hint');
  if (!form || !hint) return;
  const auto = isSwitchOn(form, 'auto');
  const hidden = isSwitchOn(form, 'hidden');
  const group = form.querySelector('[name="group"]')?.value.trim() || '';
  hint.textContent = pauseHint(auto, hidden, group);
}

function renderInspector() {
  const host = $('#inspector');
  if (!host) return;
  state.inspectorDirty = false;
  const command = state.creating ? emptyCommand() : selectedCommand();
  if (!command) {
    host.innerHTML = `<div class="inspector-empty"><strong>选择一条命令</strong><span>在左侧列表点选命令，这里会显示可编辑的检查器。</span><button type="button" data-action="addCommand">添加命令</button></div>`;
    return;
  }
  host.innerHTML = inspectorMarkup(command);
  updateInspectorHint();
}

function markInspectorDirty() {
  if (state.inspectorDirty || state.creating) return;
  state.inspectorDirty = true;
  const head = document.querySelector('#inspector .inspector-head');
  if (head) head.insertAdjacentHTML('beforeend', '<span class="edit-badge">编辑中</span>');
}

function readInspectorForm() {
  const form = $('#inspector-form');
  if (!form) return null;
  const field = name => form.querySelector(`[name="${name}"]`);
  return {
    name: field('name').value.trim(),
    command: field('command').value,
    group: field('group').value.trim(),
    directory: field('directory').value.trim(),
    auto: isSwitchOn(form, 'auto'),
    direct: isSwitchOn(form, 'direct'),
    notify: isSwitchOn(form, 'notify'),
    hidden: isSwitchOn(form, 'hidden')
  };
}

function saveInspector() {
  const data = readInspectorForm();
  if (!data) return;
  if (!data.name || !data.command.trim()) {
    showToast('命令名称和命令内容不能为空');
    return;
  }
  const existing = state.creating ? null : selectedCommand();
  data.tag = deriveTag(data);
  if (existing) {
    Object.assign(existing, data);
  } else {
    data.id = nextId();
    state.commands.push(data);
    state.selectedId = data.id;
    state.creating = false;
  }
  if (data.group && !state.groupOrder.includes(data.group)) state.groupOrder.push(data.group);
  pruneHiddenGroups();
  markDirty();
  renderLibrary();
  showToast(existing ? '已保存更改' : '已添加示例命令');
}

function cancelInspector() {
  if (state.creating) {
    state.creating = false;
    ensureSelectedCommand();
    renderLibrary();
    return;
  }
  closePopover();
  renderInspector();
}

function addCommand() {
  state.route = 'commands';
  state.creating = true;
  state.selectedId = null;
  state.query = '';
  renderLibrary();
  requestAnimationFrame(() => $('#inspector-form input[name="name"]')?.focus());
}

function uniqueCommandName(base) {
  const names = new Set(state.commands.map(command => command.name));
  let name = `${base} 副本`;
  let index = 2;
  while (names.has(name)) name = `${base} 副本 ${index++}`;
  return name;
}

function duplicateCommand() {
  const command = selectedCommand();
  if (!command) {
    showToast('先选择一条已保存的命令');
    return;
  }
  const copy = {...clone(command), id: nextId(), name: uniqueCommandName(command.name)};
  state.commands.splice(state.commands.indexOf(command) + 1, 0, copy);
  state.selectedId = copy.id;
  state.creating = false;
  markDirty();
  renderLibrary();
  showToast(`已复制「${copy.name}」`);
}

function dryRunInspector(anchor) {
  const form = $('#inspector-form');
  if (!form) return;
  const command = form.querySelector('[name="command"]').value;
  if (!command.trim()) {
    showToast('先填写命令内容');
    return;
  }
  const saved = selectedCommand();
  const name = form.querySelector('[name="name"]').value.trim() || '命令试跑';
  const success = !saved?.failed;
  const output = saved?.output || '模拟试跑完成：演示页不执行真实 shell。';
  showResultPopover({title: name, success, output, anchor, subtitle: '试跑 · 不计入历史'});
}

/* ==========================================================================
   8. 分组下拉与右键菜单
   ========================================================================== */

function selectedRecord() {
  return state.records.find(record => record.id === state.selectedRecord) || null;
}

function groupInput() {
  return $('#inspector-form input[name="group"]');
}

function positionComboMenu(menu, input) {
  if (!menu || !input) return;
  const rect = input.getBoundingClientRect();
  const width = Math.max(80, rect.width);
  menu.style.width = width + 'px';
  const left = Math.min(Math.max(8, rect.left), Math.max(8, innerWidth - width - 8));
  menu.style.left = left + 'px';
  const height = menu.offsetHeight;
  const below = innerHeight - rect.bottom - 8;
  const top = height <= below || rect.top < height + 8 ? rect.bottom + 4 : Math.max(8, rect.top - height - 4);
  menu.style.top = top + 'px';
}

function showGroupMenu(input, filterByValue = false) {
  const host = $('#popover-layer');
  if (!host || !input) return;
  const query = filterByValue ? input.value.trim().toLocaleLowerCase() : '';
  let values = orderedGroups();
  if (query) values = values.filter(group => group.toLocaleLowerCase().includes(query));
  else values.push('');
  const current = input.value.trim();
  if (!values.length) {
    host.innerHTML = '<div class="combo-menu" role="listbox" aria-label="可选分组"><div class="combo-empty">输入新分组名称，保存后创建</div></div>';
  } else {
    host.innerHTML = `<div class="combo-menu" role="listbox" aria-label="可选分组">${values.map(group => {
      const label = group || '未分组';
      const active = group === current;
      return `<button type="button" class="combo-option${active ? ' is-active' : ''}" role="option" aria-selected="${active ? 'true' : 'false'}" data-combo-option="${escapeAttr(group)}"><span>${escapeHTML(label)}</span><span class="check">${active ? '✓' : ''}</span></button>`;
    }).join('')}</div>`;
  }
  input.setAttribute('aria-expanded', 'true');
  const menu = host.querySelector('.combo-menu');
  positionComboMenu(menu, input);
}

function chooseGroupOption(value) {
  const input = groupInput();
  if (!input) return;
  input.value = value;
  closePopover();
  markInspectorDirty();
  updateInspectorHint();
  input.focus();
}

function toggleGroupMenu() {
  const input = groupInput();
  if (!input) return;
  if ($('#popover-layer .combo-menu')) {
    closePopover();
    return;
  }
  input.focus();
  showGroupMenu(input, false);
}

function openGroupContextMenu(key, x, y) {
  closePopover();
  const ungrouped = key === '__UNGROUPED__';
  const group = ungrouped ? '' : key;
  const hidden = isGroupHidden(group);
  const host = $('#popover-layer');
  if (!host) return;
  host.innerHTML = `<div class="context-menu" role="menu" aria-label="分组操作">
    <button type="button" data-group-action="hide" data-group-key="${escapeAttr(key)}">${hidden ? '恢复显示分组' : '隐藏分组'}</button>
    <button type="button" data-group-action="rename" data-group-key="${escapeAttr(key)}" ${ungrouped ? 'disabled' : ''}>重命名分组…</button>
    <button type="button" data-group-action="delete" data-group-key="${escapeAttr(key)}" class="danger" ${ungrouped ? 'disabled' : ''}>删除分组…</button>
  </div>`;
  const menu = host.querySelector('.context-menu');
  menu.style.left = Math.max(8, Math.min(x, innerWidth - menu.offsetWidth - 8)) + 'px';
  menu.style.top = Math.max(8, Math.min(y, innerHeight - menu.offsetHeight - 8)) + 'px';
}

function handleGroupAction(action, key) {
  const ungrouped = key === '__UNGROUPED__';
  const group = ungrouped ? '' : key;
  if (action === 'hide') {
    if (ungrouped) {
      state.hideUngrouped = !state.hideUngrouped;
      showToast(state.hideUngrouped ? '已隐藏「未分组」' : '已恢复显示「未分组」');
    } else if (state.hiddenGroups.has(group)) {
      state.hiddenGroups.delete(group);
      showToast(`已恢复显示分组「${group}」`);
    } else {
      state.hiddenGroups.add(group);
      showToast(`已隐藏分组「${group}」，组内命令不再出现在面板`);
    }
    markDirty();
    closePopover();
    renderLibrary();
    renderPanelList();
    return;
  }
  if (action === 'rename') {
    if (ungrouped) return;
    state.renamingGroup = group;
    closePopover();
    renderLibrary();
    return;
  }
  if (action === 'delete') {
    if (ungrouped) return;
    closePopover();
    const count = commandsInGroup(group).length;
    openConfirm({
      title: '删除分组？',
      message: count ? `将删除分组「${group}」，组内 ${count} 条命令会移入「未分组」，不会被删除。` : `将删除空分组「${group}」。`,
      confirmLabel: '删除分组',
      danger: true,
      onConfirm: () => {
        state.groupOrder = orderedGroups().filter(item => item !== group);
        state.commands.forEach(command => {
          if (command.group === group) command.group = '';
        });
        state.hiddenGroups.delete(group);
        if (state.filter.kind === 'group' && state.filter.group === group) state.filter = {kind:'all', group:''};
        state.renamingGroup = null;
        markDirty();
        ensureSelectedCommand();
        renderLibrary();
        renderPanelList();
        showToast(`已删除分组「${group}」，组内命令移入未分组`);
      }
    });
  }
}

/* ==========================================================================
   9. 执行历史
   ========================================================================== */

function historyRecords() {
  const query = state.historyQuery.trim();
  return state.records.filter(record => {
    if (state.onlyFailed && record.success) return false;
    if (query && !matchesName(record.name, query)) return false;
    return true;
  });
}

function historyDay(record) {
  if (record.day) return record.day;
  const match = String(record.time || '').match(/^(今天|昨天)/);
  return match ? match[1] : '更早';
}

function historyItem(record) {
  const selected = record.id === state.selectedRecord;
  return `<button type="button" class="history-item${selected ? ' is-selected' : ''}" data-record-id="${record.id}" aria-current="${selected ? 'true' : 'false'}">
    <i class="dot${record.success ? '' : ' failed'}"></i>
    <span class="history-item-main"><span class="history-name">${highlightName(record.name, state.historyQuery)}</span><span class="history-time">${escapeHTML(record.time)}</span></span>
    ${record.success ? '' : '<span class="fail-tag">失败</span>'}
  </button>`;
}

function historyRouteMarkup() {
  return `<div class="route route-history is-active">
    <section class="history-list-pane">
      <div class="history-head"><h2>执行历史</h2><button type="button" class="text-btn danger" data-action="clearHistory" ${state.records.length ? '' : 'disabled'}>清空</button></div>
      <div class="list-search"><div class="searchbox">${SEARCH_SMALL_SVG}<input id="history-search" type="text" placeholder="搜索命令名称" aria-label="搜索执行历史" autocomplete="off" spellcheck="false" value="${escapeAttr(state.historyQuery)}"></div></div>
      <label class="failed-toggle"><input type="checkbox" id="only-failed" ${state.onlyFailed ? 'checked' : ''}>仅失败</label>
      <div class="history-list" id="history-list"></div>
    </section>
    <article class="history-detail" id="history-detail"></article>
  </div>`;
}

function renderHistoryList() {
  const host = $('#history-list');
  if (!host) return;
  const list = historyRecords();
  if (!list.length) {
    const title = state.records.length ? '没有匹配的记录' : '暂无执行记录';
    const detail = state.records.length ? '试试其他名称，或清除筛选。' : '从命令面板执行一条命令后，记录会出现在这里。';
    const action = state.records.length ? 'clearHistoryFilters' : 'togglePanel';
    const label = state.records.length ? '清除筛选' : '呼出面板';
    host.innerHTML = `<div class="list-empty"><strong>${title}</strong><span>${detail}</span><button type="button" data-action="${action}">${label}</button></div>`;
    return;
  }
  let previousDay = null;
  let html = '';
  for (const record of list) {
    const day = historyDay(record);
    if (day !== previousDay) {
      html += `<div class="history-day">${escapeHTML(day)}</div>`;
      previousDay = day;
    }
    html += historyItem(record);
  }
  host.innerHTML = html;
}

function renderHistoryDetail() {
  const host = $('#history-detail');
  if (!host) return;
  const record = selectedRecord();
  if (!record) {
    host.innerHTML = `<div class="history-empty"><div class="list-empty"><strong>还没有记录</strong><span>手动执行命令后，这里会显示命令原文、输出与来源。</span><button type="button" data-action="togglePanel">呼出面板</button></div></div>`;
    return;
  }
  const group = record.group || '';
  const source = group || '未分组';
  host.innerHTML = `<div class="history-detail-head">
      <div><h1>${escapeHTML(record.name)}</h1><div class="history-meta"><span class="status${record.success ? '' : ' is-failure'}"><i class="dot${record.success ? '' : ' failed'}"></i>${record.success ? '执行成功' : '执行失败'}</span><span class="meta-sep" aria-hidden="true">·</span><span>${escapeHTML(record.time)}</span><span class="meta-sep" aria-hidden="true">·</span><span>${escapeHTML(record.mode || '手动执行')}</span></div></div>
      <button type="button" class="setting-btn" data-action="rerunRecord">${RERUN_SVG}重新执行</button>
    </div>
    <div class="detail-section-head"><span class="detail-label">执行内容</span><button type="button" class="copy-btn" data-action="copyCommand" ${record.command ? '' : 'disabled'}>${COPY_SVG}复制命令</button></div>
    <pre class="code-block">${escapeHTML(record.command || '')}</pre>
    <div class="detail-section-head"><span class="detail-label">输出结果</span><button type="button" class="copy-btn" data-action="copyOutput" ${record.output ? '' : 'disabled'}>${COPY_SVG}复制输出</button></div>
    <pre class="code-block output-block">${escapeHTML(record.output || '（无输出）')}</pre>
    <div class="history-source"><span>来源</span><button type="button" data-action="jumpToGroup" data-group="${escapeAttr(group)}">命令库 · ${escapeHTML(source)}</button></div>`;
}

function rerunRecord() {
  const record = selectedRecord();
  if (!record) return;
  const next = {
    id: nextId(),
    name: record.name,
    command: record.command,
    success: record.success,
    group: record.group || '',
    day: '今天',
    time: '今天 ' + formatClock(),
    mode: '手动执行',
    output: (record.output || '').slice(0, 500)
  };
  state.records.unshift(next);
  state.records = state.records.slice(0, 100);
  state.selectedRecord = next.id;
  if (state.onlyFailed && next.success) {
    state.onlyFailed = false;
    const checkbox = $('#only-failed');
    if (checkbox) checkbox.checked = false;
  }
  markDirty();
  ensureRecordSelection();
  renderHistoryList();
  renderHistoryDetail();
  showToast(`已重新模拟执行「${record.name}」`);
}

/* ==========================================================================
   10. 设置
   ========================================================================== */

function switchMarkup(key, checked, label) {
  return `<button type="button" class="switch" role="switch" aria-label="${escapeAttr(label)}" aria-checked="${checked ? 'true' : 'false'}" data-setting="${key}"></button>`;
}

function settingsRouteMarkup() {
  const settings = state.settings;
  return `<div class="route route-settings is-active"><div class="settings-body">
    <header class="settings-head"><h1>设置</h1><span class="version">1.9.0</span></header>

    <section class="settings-section"><h3>呼出与输入</h3><div class="settings-card">
      <div class="setting-row"><div class="setting-main"><div class="setting-name">全局快捷键</div><div class="setting-desc">在任何应用中打开或关闭命令面板。</div></div><div class="setting-actions"><button type="button" class="setting-btn mono" data-action="recordShortcut" aria-label="录制全局快捷键">${escapeHTML(settings.shortcut || '未设置')}</button><button type="button" class="setting-btn quiet" data-action="clearShortcut" ${settings.shortcut ? '' : 'disabled'}>清除</button></div></div>
      <div class="setting-row"><div class="setting-main"><div class="setting-name">面板输入法</div><div class="setting-desc">打开时切换，关闭后恢复原输入法。</div></div><span class="setting-select"><select id="input-source" aria-label="面板输入法"><option value="不切换" ${settings.input === '不切换' ? 'selected' : ''}>不切换</option><option value="ABC" ${settings.input === 'ABC' ? 'selected' : ''}>ABC</option><option value="简体拼音" ${settings.input === '简体拼音' ? 'selected' : ''}>简体拼音</option></select>${CHEVRON_SVG}</span></div>
    </div></section>

    <section class="settings-section"><h3>启动、通知与更新</h3><div class="settings-card">
      <div class="setting-row"><div class="setting-main"><div class="setting-name">登录时启动</div><div class="setting-desc">随 macOS 登录自动运行。</div></div>${switchMarkup('launch', settings.launch, '登录时启动')}</div>
      <div class="setting-row"><div class="setting-main"><div class="setting-name">系统通知</div><div class="setting-desc">每条命令可单独设置完成通知。</div></div><div class="setting-actions"><button type="button" class="setting-btn" data-action="openNotifications">打开系统设置 ↗</button></div></div>
      <div class="setting-row"><div class="setting-main"><div class="setting-name">自动检查更新</div><div class="setting-desc">启动时检查新版本，有更新时提醒。</div></div><div class="setting-actions"><button type="button" class="setting-btn quiet" data-action="checkUpdates">立即检查</button>${switchMarkup('updates', settings.updates, '自动检查更新')}</div></div>
    </div></section>

    <section class="settings-section"><h3>配置文件</h3><div class="settings-card">
      <div class="setting-row"><div class="setting-main"><div class="setting-name">备份与恢复</div><div class="setting-desc">导入会替换命令、分组和通用设置。</div></div><div class="setting-actions"><button type="button" class="setting-btn" data-action="exportConfig">导出</button><button type="button" class="setting-btn" data-action="importConfig">导入…</button></div></div>
      <div class="setting-row"><code class="config-path">~/.config/menu-bar-executor/settings.json</code><button type="button" class="setting-btn" data-action="revealConfig">在 Finder 中显示</button></div>
    </div></section>
  </div></div>`;
}

/* ==========================================================================
   11. 浮层、确认框与提示
   ========================================================================== */

function closePopover() {
  const host = $('#popover-layer');
  if (host) host.innerHTML = '';
  const input = groupInput();
  if (input) input.setAttribute('aria-expanded', 'false');
}

function showResultPopover({title, success = true, output = '', anchor = null, subtitle = ''}) {
  closePopover();
  const host = $('#popover-layer');
  if (!host) return;
  host.innerHTML = `<section class="popover" role="dialog" aria-label="执行结果">
    <div class="popover-head"><i class="dot${success ? '' : ' failed'}"></i><h3>${escapeHTML(title)}</h3><span class="popover-status${success ? '' : ' is-failure'}">${success ? '执行成功' : '执行失败'}</span><button type="button" class="text-btn" data-action="closePopover" aria-label="关闭">×</button></div>
    ${subtitle ? `<div class="popover-sub">${escapeHTML(subtitle)}</div>` : ''}
    <pre>${escapeHTML(output || '（无输出）')}</pre>
    <div class="popover-actions"><button type="button" data-action="copyResult" ${output ? '' : 'disabled'}>复制结果</button><button type="button" class="quiet" data-action="closePopover">关闭</button></div>
  </section>`;
  const popover = host.querySelector('.popover');
  if (!popover) return;
  const rect = anchor?.getBoundingClientRect?.();
  let left = 12;
  let top = 12;
  if (rect) {
    left = Math.max(12, Math.min(rect.left, innerWidth - popover.offsetWidth - 12));
    top = rect.bottom + 8;
    if (top + popover.offsetHeight > innerHeight - 12) top = Math.max(12, rect.top - popover.offsetHeight - 8);
  }
  popover.style.left = left + 'px';
  popover.style.top = top + 'px';
}

function openConfirm({title, message, confirmLabel, danger = false, onConfirm}) {
  closePopover();
  state.confirmAction = onConfirm || null;
  const host = $('#modal-layer');
  if (!host) return;
  host.innerHTML = `<div class="modal-backdrop"><section class="modal-card" role="dialog" aria-modal="true" aria-label="${escapeAttr(title)}"><h2>${escapeHTML(title)}</h2><p>${escapeHTML(message)}</p><div class="modal-actions"><button type="button" data-action="cancelConfirm">取消</button><button type="button" class="${danger ? 'danger-primary' : 'primary'}" data-action="confirmAction">${escapeHTML(confirmLabel || '确认')}</button></div></section></div>`;
  requestAnimationFrame(() => host.querySelector('[data-action="confirmAction"]')?.focus());
}

function closeConfirm() {
  const host = $('#modal-layer');
  if (host) host.innerHTML = '';
  state.confirmAction = null;
}

function runConfirm() {
  const action = state.confirmAction;
  closeConfirm();
  action?.();
}

/* ==========================================================================
   12. 命令库绑定（分隔条、重命名）
   ========================================================================== */

function bindLibraryChrome() {
  const splitter = $('#list-splitter');
  if (splitter) {
    splitter.addEventListener('pointerdown', event => {
      event.preventDefault();
      const pane = $('.command-list-pane');
      const route = $('.route-commands');
      if (!pane || !route) return;
      const startX = event.clientX;
      const startWidth = pane.getBoundingClientRect().width;
      const routeWidth = route.getBoundingClientRect().width;
      const min = 280;
      const max = Math.max(min, Math.min(routeWidth - 320 - 7, 480));
      const onMove = moveEvent => {
        const width = Math.max(min, Math.min(max, startWidth + moveEvent.clientX - startX));
        state.listWidth = Math.round(width);
        pane.style.setProperty('--list-w', state.listWidth + 'px');
        splitter.setAttribute('aria-valuenow', String(state.listWidth));
      };
      const onUp = () => {
        document.removeEventListener('pointermove', onMove);
        document.removeEventListener('pointerup', onUp);
        document.body.classList.remove('is-resizing');
      };
      document.addEventListener('pointermove', onMove);
      document.addEventListener('pointerup', onUp);
      document.body.classList.add('is-resizing');
    });
    splitter.addEventListener('keydown', event => {
      if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
      event.preventDefault();
      const pane = $('.command-list-pane');
      if (!pane) return;
      state.listWidth = Math.max(280, Math.min(480, state.listWidth + (event.key === 'ArrowRight' ? 16 : -16)));
      pane.style.setProperty('--list-w', state.listWidth + 'px');
      splitter.setAttribute('aria-valuenow', String(state.listWidth));
    });
  }

  const renameInput = $('#group-rename-input');
  if (renameInput) {
    const oldName = renameInput.dataset.old || '';
    const commit = () => {
      if (state.renamingGroup === null) return;
      state.renamingGroup = null;
      const nextName = renameInput.value.trim();
      if (!nextName || nextName === oldName) {
        renderLibrary();
        return;
      }
      if (orderedGroups().includes(nextName)) {
        showToast(`分组「${nextName}」已存在`);
        renderLibrary();
        return;
      }
      state.groupOrder = orderedGroups().map(group => group === oldName ? nextName : group);
      state.commands.forEach(command => {
        if (command.group === oldName) command.group = nextName;
      });
      if (state.hiddenGroups.has(oldName)) {
        state.hiddenGroups.delete(oldName);
        state.hiddenGroups.add(nextName);
      }
      if (state.filter.kind === 'group' && state.filter.group === oldName) state.filter.group = nextName;
      markDirty();
      showToast(`已重命名为「${nextName}」`);
      renderLibrary();
    };
    renameInput.addEventListener('keydown', event => {
      if (event.isComposing || event.keyCode === 229) return;
      if (event.key === 'Enter') {
        event.preventDefault();
        commit();
      }
      if (event.key === 'Escape') {
        state.renamingGroup = null;
        renderLibrary();
      }
    });
    renameInput.addEventListener('blur', () => {
      if (state.renamingGroup !== null) commit();
    });
    requestAnimationFrame(() => {
      renameInput.focus();
      renameInput.select();
    });
  }
}

/* ==========================================================================
   13. 路由与动作
   ========================================================================== */

function handleRoute(element) {
  const route = element.dataset.route;
  const insideLibrary = !!element.closest('#win-library');
  if (route === 'commands') {
    state.route = 'commands';
    state.query = '';
    state.creating = false;
    if (element.dataset.filterKind === 'group') state.filter = {kind:'group', group: element.dataset.group || ''};
    else state.filter = {kind:'all', group:''};
    ensureSelectedCommand();
    ensureSelectionInFilter();
    renderLibrary();
  } else {
    state.route = route;
    state.creating = false;
    state.renamingGroup = null;
    renderLibrary();
  }
  if (!insideLibrary) $('#library')?.scrollIntoView({behavior:'smooth', block:'start'});
}

function runAction(action, button) {
  switch (action) {
    case 'togglePanel':
      setPanelOpen(!state.panelOpen);
      return true;
    case 'toggleTheme':
      setTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark', true);
      return true;
    case 'resetDemo':
      resetDemo();
      return true;
    case 'newGroup':
      showToast('新建分组示意：正式版本在侧栏输入名称后回车。');
      return true;
    case 'clearPanelSearch':
      clearPanelSearch();
      return true;
    case 'clearCommandSearch':
      state.query = '';
      if ($('#command-search')) $('#command-search').value = '';
      renderCommandList();
      $('#command-search')?.focus();
      return true;
    case 'clearHistoryFilters': {
      state.historyQuery = '';
      state.onlyFailed = false;
      if ($('#history-search')) $('#history-search').value = '';
      if ($('#only-failed')) $('#only-failed').checked = false;
      ensureRecordSelection();
      renderHistoryList();
      renderHistoryDetail();
      return true;
    }
    case 'toggleGroupMenu':
      toggleGroupMenu();
      return true;
    case 'directory':
      showToast('目录选择示意：正式版本打开 macOS 目录选择器；演示页可直接填写路径。');
      return true;
    case 'dryRunInspector':
      dryRunInspector(button);
      return true;
    case 'duplicateCommand':
      duplicateCommand();
      return true;
    case 'cancelInspector':
      cancelInspector();
      return true;
    case 'saveInspector':
      saveInspector();
      return true;
    case 'addCommand':
      addCommand();
      return true;
    case 'clearHistory':
      openConfirm({
        title: '清空执行历史？',
        message: '清空示例中的全部执行记录，点击「重置」或刷新页面可恢复。',
        confirmLabel: '清空历史',
        danger: true,
        onConfirm: () => {
          state.records = [];
          state.selectedRecord = null;
          markDirty();
          ensureRecordSelection();
          renderHistoryList();
          renderHistoryDetail();
          showToast('已清空示例执行历史');
        }
      });
      return true;
    case 'rerunRecord':
      rerunRecord();
      return true;
    case 'copyCommand':
      copyText(selectedRecord()?.command || '');
      return true;
    case 'copyOutput':
      copyText(selectedRecord()?.output || '');
      return true;
    case 'jumpToGroup': {
      const group = button.dataset.group || '';
      state.route = 'commands';
      state.query = '';
      state.creating = false;
      state.filter = {kind:'group', group};
      ensureSelectedCommand();
      ensureSelectionInFilter();
      renderLibrary();
      return true;
    }
    case 'cancelConfirm':
      closeConfirm();
      return true;
    case 'confirmAction':
      runConfirm();
      return true;
    case 'closePopover':
      closePopover();
      return true;
    case 'copyResult': {
      const pre = $('#popover-layer .popover pre');
      copyText(pre?.textContent || '');
      return true;
    }
    case 'recordShortcut':
      showToast('快捷键录制示意：正式版本使用原生录制控件。');
      return true;
    case 'clearShortcut':
      state.settings.shortcut = '';
      markDirty();
      renderLibrary();
      showToast('已清除示例快捷键');
      return true;
    case 'exportConfig':
      showToast('导出示意：正式版本选择位置保存 JSON 配置。');
      return true;
    case 'importConfig':
      showToast('导入示意：正式版本选择 JSON 文件后替换示例配置。');
      return true;
    case 'revealConfig':
      showToast('正式版本在 Finder 中定位 ~/.config/menu-bar-executor/settings.json。');
      return true;
    case 'openNotifications':
      showToast('正式版本打开系统通知设置；演示页不读取系统权限。');
      return true;
    case 'checkUpdates':
      showToast('检查更新示意：演示页不发起网络请求。');
      return true;
    default:
      return false;
  }
}

function resetDemo() {
  state.commands = clone(seedCommands);
  state.records = clone(seedRecords);
  state.groupOrder = [...seedGroupOrder];
  state.hiddenGroups = new Set();
  state.hideUngrouped = false;
  state.route = 'commands';
  state.filter = {kind:'all', group:''};
  state.selectedId = 1;
  state.creating = false;
  state.query = '';
  state.renamingGroup = null;
  state.panelQuery = '';
  state.panelActive = 0;
  state.historyQuery = '';
  state.onlyFailed = false;
  state.selectedRecord = 101;
  state.listWidth = 360;
  state.settings = {...seedSettings};
  closePopover();
  closeConfirm();
  $('#reset-demo')?.classList.remove('is-dirty');
  renderPanel();
  renderLibrary();
  updateMetaUI();
  updateStageToggle();
  showToast('已恢复初始示例数据');
}

/* ==========================================================================
   14. 事件绑定
   ========================================================================== */

function findPanelCommand(id) {
  return state.commands.find(command => command.id === id) || null;
}

document.addEventListener('click', event => {
  const target = event.target;
  if (target.classList?.contains('modal-backdrop')) {
    closeConfirm();
    return;
  }
  if (!target.closest?.('#popover-layer') && !target.closest?.('#inspector-group-combo')) {
    closePopover();
  }

  const button = target.closest?.('button');
  const action = button?.dataset.action;
  const groupAction = button?.dataset.groupAction;

  if (button?.classList.contains('combo-option')) {
    chooseGroupOption(button.dataset.comboOption || '');
    return;
  }
  if (groupAction) {
    handleGroupAction(groupAction, button.dataset.groupKey);
    return;
  }

  const inspectorToggle = target.closest?.('#inspector-form [data-toggle]');
  if (inspectorToggle) {
    const next = inspectorToggle.getAttribute('aria-checked') !== 'true';
    inspectorToggle.setAttribute('aria-checked', next ? 'true' : 'false');
    markInspectorDirty();
    updateInspectorHint();
    return;
  }

  const settingToggle = target.closest?.('[data-setting]');
  if (settingToggle) {
    const key = settingToggle.dataset.setting;
    state.settings[key] = !state.settings[key];
    settingToggle.setAttribute('aria-checked', state.settings[key] ? 'true' : 'false');
    markDirty();
    return;
  }

  const panelResult = target.closest?.('[data-panel-result]');
  if (panelResult) {
    const command = findPanelCommand(Number(panelResult.dataset.panelResult));
    if (command) showResultPopover({title: command.name, success: !command.failed, output: command.output || '（无输出）', anchor: panelResult, subtitle: '自动执行结果'});
    return;
  }

  const execute = target.closest?.('[data-execute]');
  if (execute) {
    const command = findPanelCommand(Number(execute.dataset.execute));
    if (command) executeCommand(command);
    return;
  }

  const recordButton = target.closest?.('[data-record-id]');
  if (recordButton) {
    state.selectedRecord = Number(recordButton.dataset.recordId);
    renderHistoryList();
    renderHistoryDetail();
    return;
  }

  const commandRowButton = target.closest?.('.cmd-row[data-command-id]');
  if (commandRowButton) {
    state.creating = false;
    state.selectedId = Number(commandRowButton.dataset.commandId);
    renderCommandList();
    renderInspector();
    return;
  }

  const routeButton = target.closest?.('[data-route]');
  if (routeButton) {
    handleRoute(routeButton);
    return;
  }

  if (action && runAction(action, button)) return;

  if (!target.closest?.('#popover-layer') && !target.closest?.('#inspector-group-combo') && !target.closest?.('#modal-layer')) {
    closePopover();
  }

  const searchbox = target.closest?.('.searchbox');
  if (searchbox && !target.closest('input,button')) searchbox.querySelector('input')?.focus();
});

document.addEventListener('contextmenu', event => {
  const item = event.target.closest?.('.group-nav[data-group-key]');
  if (!item) return;
  event.preventDefault();
  openGroupContextMenu(item.dataset.groupKey, event.clientX, event.clientY);
});

document.addEventListener('compositionstart', event => {
  if (event.target.matches?.('input,textarea')) composingInput = event.target;
});

document.addEventListener('compositionend', event => {
  if (event.target !== composingInput) return;
  composingInput = null;
  handleInput(event.target);
});

function handleInput(target) {
  if (target.closest?.('#inspector-form')) markInspectorDirty();
  if (target.id === 'palette-search') {
    state.panelQuery = target.value;
    state.panelActive = 0;
    renderPanelList();
    return;
  }
  if (target.id === 'command-search') {
    state.query = target.value;
    renderCommandList();
    return;
  }
  if (target.id === 'history-search') {
    state.historyQuery = target.value;
    ensureRecordSelection();
    renderHistoryList();
    renderHistoryDetail();
    return;
  }
  if (target.matches?.('#inspector-group-combo input[name="group"]')) {
    updateInspectorHint();
    const menu = $('#popover-layer .combo-menu');
    if (menu) showGroupMenu(target, true);
  }
}

document.addEventListener('input', event => {
  if (event.isComposing || event.target === composingInput) return;
  if (event.inputType === 'insertCompositionText') return;
  handleInput(event.target);
});

document.addEventListener('change', event => {
  if (event.target.id === 'input-source') {
    state.settings.input = event.target.value;
    markDirty();
    return;
  }
  if (event.target.id === 'only-failed') {
    state.onlyFailed = event.target.checked;
    ensureRecordSelection();
    renderHistoryList();
    renderHistoryDetail();
  }
});

document.addEventListener('submit', event => {
  if (event.target.id !== 'inspector-form') return;
  event.preventDefault();
  saveInspector();
});

document.addEventListener('keydown', event => {
  if (event.key === 'Meta') {
    state.metaHeld = true;
    updateMetaUI();
    return;
  }
  if (event.isComposing || event.keyCode === 229) return;

  if ($('#modal-layer').firstChild) {
    if (event.key === 'Escape') {
      event.preventDefault();
      closeConfirm();
    }
    return;
  }

  const input = groupInput();
  const combo = $('#popover-layer .combo-menu');
  if (input && document.activeElement === input) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (!combo) showGroupMenu(input, false);
      const current = [...$$('#popover-layer .combo-option')];
      if (!current.length) return;
      let index = current.findIndex(option => option.classList.contains('is-active'));
      if (event.key === 'ArrowDown') index = index < 0 ? 0 : (index + 1) % current.length;
      else index = index <= 0 ? current.length - 1 : index - 1;
      current.forEach((option, optionIndex) => {
        option.classList.toggle('is-active', optionIndex === index);
        option.setAttribute('aria-selected', optionIndex === index ? 'true' : 'false');
      });
      current[index].scrollIntoView({block:'nearest'});
      return;
    }
    if (event.key === 'Enter' && combo) {
      event.preventDefault();
      const active = $('#popover-layer .combo-option.is-active') || $('#popover-layer .combo-option');
      active?.click();
      return;
    }
    if (event.key === 'Escape' && combo) {
      event.preventDefault();
      closePopover();
      return;
    }
    if (event.key === 'Tab' && combo) {
      closePopover();
      return;
    }
  }

  if (event.key === 'Escape') {
    if ($('#popover-layer').firstChild) {
      event.preventDefault();
      closePopover();
      return;
    }
    if (state.panelOpen && panelFocusContext()) {
      event.preventDefault();
      if (state.panelQuery) clearPanelSearch();
      else setPanelOpen(false);
      return;
    }
    return;
  }

  if (event.ctrlKey && event.altKey && (event.code === 'Space' || event.key === ' ')) {
    event.preventDefault();
    setPanelOpen(!state.panelOpen);
    return;
  }

  if (event.metaKey && /^[1-9]$/.test(event.key)) {
    const active = document.activeElement;
    const typing = active?.matches?.('input,textarea,select') && !active.closest?.('#win-palette');
    if (state.panelOpen && !typing) {
      event.preventDefault();
      const list = panelCommands();
      const command = list[Number(event.key) - 1];
      if (command) executeCommand(command);
    }
    return;
  }

  if (state.panelOpen && panelFocusContext()) {
    const list = panelCommands();
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (!list.length) return;
      state.panelActive = Math.max(0, Math.min(list.length - 1, state.panelActive + (event.key === 'ArrowDown' ? 1 : -1)));
      updatePanelSelection(true);
      return;
    }
    if (event.key === 'Enter' && list[state.panelActive]) {
      event.preventDefault();
      executeCommand(list[state.panelActive]);
    }
  }
});

document.addEventListener('keyup', event => {
  if (event.key === 'Meta') {
    state.metaHeld = false;
    updateMetaUI();
  }
});

window.addEventListener('blur', () => {
  state.metaHeld = false;
  updateMetaUI();
});

document.addEventListener('pointermove', event => {
  const row = event.target.closest?.('#palette-list .palette-row');
  if (!row) return;
  const index = Number(row.dataset.panelIndex);
  if (Number.isInteger(index) && index !== state.panelActive) {
    state.panelActive = index;
    updatePanelSelection(false);
  }
});

window.addEventListener('resize', () => {
  const menu = $('#popover-layer .combo-menu');
  const input = groupInput();
  if (menu && input) positionComboMenu(menu, input);
});

window.addEventListener('scroll', () => {
  const menu = $('#popover-layer .combo-menu');
  const input = groupInput();
  if (menu && input) positionComboMenu(menu, input);
}, true);

/* ==========================================================================
   15. 启动
   ========================================================================== */

setTheme(document.documentElement.dataset.theme || 'light', false);
updateClock();
setInterval(updateClock, 30000);
renderPanel();
renderLibrary();
updateMetaUI();
updateStageToggle();

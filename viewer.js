const root = document.documentElement;
const stateKey = `act-as-pr:${location.pathname}`;
const commitRail = document.querySelector('.commit-rail');
const railTrigger = commitRail.querySelector('.commit-rail-trigger');
const railPanel = commitRail.querySelector('.commit-rail-panel');
const railList = commitRail.querySelector('.commit-rail-list');
const railItems = commitRail.querySelectorAll('[data-commit-target]');
const railMarkers = commitRail.querySelectorAll('[data-rail-marker]');
let selectedTab = 'files';
let selectedCommit = '';
let pointerInRail = false;
let keyboardInRail = false;
let restoringFocus = false;

function selectTab(name) {
  if (!document.querySelector(`[data-view="${name}"]`)) name = 'files';
  selectedTab = name;
  document.querySelectorAll('[data-tab]').forEach(button => {
    const active = button.dataset.tab === name;
    button.classList.toggle('active', active);
    button.setAttribute('aria-selected', String(active));
  });
  document.querySelectorAll('[data-view]').forEach(pane => {
    pane.hidden = pane.dataset.view !== name;
  });
}

function showCommit(id) {
  const target = [...document.querySelectorAll('[data-commit-detail]')].find(item => item.dataset.commitDetail === id);
  selectedCommit = target ? id : '';
  document.querySelector('[data-commits-list]').hidden = Boolean(target);
  document.querySelectorAll('[data-commit-detail]').forEach(detail => {
    detail.hidden = detail !== target;
  });
  commitRail.hidden = !target;
  if (!target) {
    pointerInRail = false;
    keyboardInRail = false;
  }
  setRailOpen(false);
  railItems.forEach(item => {
    if (item.dataset.commitTarget === selectedCommit) item.setAttribute('aria-current', 'true');
    else item.removeAttribute('aria-current');
  });
  railMarkers.forEach(marker => {
    marker.toggleAttribute('data-current', marker.dataset.railMarker === selectedCommit);
  });
  scrollIntoContainer(railTrigger, railTrigger.querySelector('[data-current]'));
}

// 入力の種類をここで決める。focus のイベントは入力の情報を持たないので、:focus-visible に任せる
function inputKind(event) {
  if (event.type === 'click') return event.detail === 0 ? 'keyboard' : 'other';
  return event.pointerType === 'mouse' ? 'mouse' : 'other';
}

function isRailOpen() {
  return commitRail.hasAttribute('data-open');
}

function setRailOpen(open, afterPointerLeft = false) {
  // 閉じる猶予の間に戻ったときはカードが見えたままなので、一覧の位置を動かさない
  const reveal = open && getComputedStyle(railPanel).visibility === 'hidden';
  commitRail.toggleAttribute('data-open', open);
  commitRail.toggleAttribute('data-pointer-left', !open && afterPointerLeft);
  railTrigger.setAttribute('aria-expanded', String(open));
  if (reveal) revealCurrentCommit();
}

// 猶予なしで閉じる。restoreFocus のときはフォーカスをマーカー列へ戻す。呼ぶ順番は気にしなくてよい
function closeRail({ restoreFocus = false } = {}) {
  setRailOpen(false);
  if (!restoreFocus) return;
  restoringFocus = true;
  railTrigger.focus({ preventScroll: true });
  restoringFocus = false;
}

function revealCurrentCommit() {
  scrollIntoContainer(railList, railList.querySelector('[aria-current="true"]'));
}

function scrollIntoContainer(container, item) {
  if (!item) return;
  const containerBounds = container.getBoundingClientRect();
  const itemBounds = item.getBoundingClientRect();
  if (itemBounds.top < containerBounds.top) {
    container.scrollTop += itemBounds.top - containerBounds.top;
  } else if (itemBounds.bottom > containerBounds.bottom) {
    container.scrollTop += itemBounds.bottom - containerBounds.bottom;
  }
}

function focusRailItem(step) {
  const items = [...railItems];
  const index = items.indexOf(document.activeElement);
  const next = index < 0
    ? railList.querySelector('[aria-current="true"]') ?? items[0]
    : items[Math.min(Math.max(index + step, 0), items.length - 1)];
  setRailOpen(true);
  next.focus();
}

function setMode(mode) {
  if (mode !== 'unified' && mode !== 'split') mode = 'unified';
  root.dataset.mode = mode;
  document.querySelectorAll('[data-set-mode]').forEach(item => {
    const active = item.dataset.setMode === mode;
    item.classList.toggle('active', active);
    item.setAttribute('aria-pressed', String(active));
  });
}

function historyView() {
  return { actAsPR: true, tab: selectedTab, commit: selectedCommit, y: scrollY };
}

function navigateTo(tab, commit = '') {
  if (tab !== 'commits') commit = '';
  if (tab === selectedTab && commit === selectedCommit) return;
  history.replaceState(historyView(), '', location.href);
  selectTab(tab);
  showCommit(commit);
  history.pushState({ ...historyView(), y: 0 }, '', location.href.split('#')[0]);
  scrollTo({ top: 0, behavior: 'instant' });
}

document.querySelectorAll('[data-tab]').forEach(button => {
  button.addEventListener('click', () => {
    navigateTo(button.dataset.tab);
  });
});
document.querySelectorAll('[data-commit-target]').forEach(button => {
  button.addEventListener('click', event => {
    // マウスやタッチで選んだとき（detail が 1 以上）はフォーカスを動かさない
    closeRail({ restoreFocus: commitRail.contains(button) && inputKind(event) === 'keyboard' });
    navigateTo('commits', button.dataset.commitTarget);
  });
});
// タッチ兼用端末ではタップでも pointerenter / pointerleave が届き、タップの後も :hover が残る
commitRail.addEventListener('pointerenter', event => {
  if (inputKind(event) !== 'mouse') return;
  pointerInRail = true;
  setRailOpen(true);
});
railTrigger.addEventListener('focus', () => {
  if (!restoringFocus && railTrigger.matches(':focus-visible')) setRailOpen(true);
});
railTrigger.addEventListener('click', () => setRailOpen(!isRailOpen()));
commitRail.addEventListener('keydown', event => {
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  focusRailItem(event.key === 'ArrowDown' ? 1 : -1);
  event.preventDefault();
});
document.addEventListener('keydown', event => {
  if (event.key !== 'Escape' || !isRailOpen()) return;
  closeRail({ restoreFocus: commitRail.contains(document.activeElement) });
  event.preventDefault();
});
commitRail.addEventListener('pointerleave', event => {
  if (inputKind(event) !== 'mouse') return;
  pointerInRail = false;
  if (!keyboardInRail) setRailOpen(false, true);
});
// タップやクリックで移ったフォーカスが外れても閉じない。カード内の見出しなどを押しただけでも外れるため
commitRail.addEventListener('focusin', event => {
  keyboardInRail = event.target.matches(':focus-visible');
});
commitRail.addEventListener('pointerdown', () => {
  keyboardInRail = false;
});
commitRail.addEventListener('focusout', event => {
  if (commitRail.contains(event.relatedTarget) || !keyboardInRail) return;
  keyboardInRail = false;
  if (!pointerInRail) setRailOpen(false);
});
document.querySelectorAll('[data-back-commits]').forEach(button => {
  button.addEventListener('click', () => navigateTo('commits'));
});
document.querySelectorAll('[data-set-mode]').forEach(button => {
  button.addEventListener('click', () => setMode(button.dataset.setMode));
});
document.querySelectorAll('.copy-path').forEach(button => {
  let resetTimer;
  button.addEventListener('click', async event => {
    event.preventDefault();
    event.stopPropagation();
    const path = button.dataset.copyPath;
    let copied = false;
    if (navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(path);
        copied = true;
      } catch (_) {
        // Local file previews may not have Clipboard API permission.
      }
    }
    if (!copied) {
      const field = document.createElement('textarea');
      field.value = path;
      field.setAttribute('readonly', '');
      field.style.position = 'fixed';
      field.style.opacity = '0';
      document.body.append(field);
      field.select();
      try { copied = document.execCommand('copy'); } catch (_) { /* Clipboard access was denied. */ }
      field.remove();
      button.focus();
    }
    const message = copied ? 'Copied' : 'Copy failed';
    button.querySelector('.copy-feedback').textContent = message;
    button.setAttribute('aria-label', `${message}: ${path}`);
    button.title = message;
    clearTimeout(resetTimer);
    resetTimer = setTimeout(() => {
      button.querySelector('.copy-feedback').textContent = '';
      button.setAttribute('aria-label', `Copy path for ${path}`);
      button.title = 'Copy file path';
    }, 2000);
  });
});

function setViewed(card, value) {
  const button = card.querySelector('.viewed-toggle');
  const path = card.querySelector('.file-path').textContent;
  card.dataset.viewed = String(value);
  button.setAttribute('aria-pressed', String(value));
  button.setAttribute('aria-label', `${value ? 'Unmark' : 'Mark'} ${path} as viewed`);
  const link = document.querySelector(`.nav-file[href="#${card.id}"]`);
  if (link) link.classList.toggle('viewed', value);
}

function updateViewedProgress(workspace) {
  const viewed = workspace.querySelectorAll('.file-card[data-viewed="true"]').length;
  const total = workspace.querySelectorAll('.file-card').length;
  workspace.previousElementSibling.querySelector('.viewed-progress').textContent = `${viewed} of ${total} viewed`;
}

document.querySelectorAll('.file-card').forEach(card => {
  card.querySelector('.viewed-toggle').addEventListener('click', event => {
    event.preventDefault();
    event.stopPropagation();
    const value = card.dataset.viewed !== 'true';
    setViewed(card, value);
    card.open = !value;
    updateViewedProgress(card.closest('.workspace'));
    saveUIState();
  });
});
window.addEventListener('popstate', event => {
  if (!event.state?.actAsPR) return;
  selectTab(event.state.tab);
  showCommit(event.state.tab === 'commits' ? event.state.commit : '');
  if (!location.hash) requestAnimationFrame(() => scrollTo({ top: event.state.y || 0, behavior: 'instant' }));
});

const backToTop = document.getElementById('back-to-top');
function updateBackToTop() {
  backToTop.hidden = scrollY < 400;
}
window.addEventListener('scroll', updateBackToTop, { passive: true });
backToTop.addEventListener('click', () => {
  scrollTo({ top: 0, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' });
});
updateBackToTop();

// Highlight a small set of common source tokens without interpreting diff text as HTML.
const sourceFiles = /\.(go|js|ts|jsx|tsx|rb|py|rs|java|c|h|cpp|css|html|json|yml|yaml)$/i;
const tokenPattern = /(\/\/[^\n]*|#[^\n]*|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\b(?:func|package|import|return|if|else|for|range|var|const|let|function|class|def|end|module|type|struct|interface|public|private|async|await|true|false|null|nil)\b)/g;
document.querySelectorAll('.file-card').forEach(card => {
  const path = card.querySelector('.file-path').textContent;
  if (!sourceFiles.test(path)) return;
  card.querySelectorAll('.code-text').forEach(node => {
    const text = node.textContent;
    if (text.length > 4000) return;
    const changes = [];
    let offset = 0;
    node.childNodes.forEach(child => {
      const end = offset + child.textContent.length;
      if (child.nodeType === Node.ELEMENT_NODE && child.classList.contains('inline-change')) changes.push([offset, end]);
      offset = end;
    });
    const fragment = document.createDocumentFragment();
    const appendPart = (start, end, tokenClass) => {
      while (start < end) {
        const change = changes.find(([from, to]) => start >= from && start < to);
        const next = Math.min(end, change ? change[1] : (changes.find(([from]) => from > start)?.[0] ?? end));
        let part = document.createTextNode(text.slice(start, next));
        if (change) {
          const span = document.createElement('span');
          span.className = 'inline-change';
          span.append(part);
          part = span;
        }
        if (tokenClass) {
          const span = document.createElement('span');
          span.className = tokenClass;
          span.append(part);
          part = span;
        }
        fragment.append(part);
        start = next;
      }
    };
    tokenPattern.lastIndex = 0;
    let match, from = 0;
    while ((match = tokenPattern.exec(text))) {
      appendPart(from, match.index, '');
      const tokenClass = match[0].startsWith('//') || match[0].startsWith('#') ? 'token-comment' : match[0].startsWith('"') || match[0].startsWith("'") ? 'token-string' : 'token-keyword';
      appendPart(match.index, tokenPattern.lastIndex, tokenClass);
      from = tokenPattern.lastIndex;
    }
    if (from) {
      appendPart(from, text.length, '');
      node.replaceChildren(fragment);
    }
  });
});

document.querySelectorAll('nav[id$="-nav"] a').forEach(link => {
  link.addEventListener('click', () => {
    history.replaceState(historyView(), '', location.href);
    const target = document.getElementById(link.hash.slice(1));
    if (target) target.open = true;
  });
});

function saveUIState() {
  try {
    const collapsed = [...document.querySelectorAll('.file-card:not([open])')].map(card => card.dataset.fileKey);
    const viewed = [...document.querySelectorAll('.file-card[data-viewed="true"]')].map(card => [card.dataset.fileKey, card.dataset.reviewFingerprint]);
    const navScroll = [...document.querySelectorAll('nav[id$="-nav"]')].map(nav => [nav.id, nav.scrollTop]);
    sessionStorage.setItem(stateKey, JSON.stringify({ tab: selectedTab, commit: selectedCommit, mode: root.dataset.mode, collapsed, viewed, navScroll, x: scrollX, y: scrollY }));
  } catch (_) {
    // Browser privacy settings may disable session storage.
  }
}

function restoreUIState() {
  try {
    const saved = JSON.parse(sessionStorage.getItem(stateKey) || 'null');
    if (!saved) return;
    selectTab(saved.tab);
    showCommit(saved.commit);
    setMode(saved.mode);
    const collapsed = new Set(saved.collapsed || []);
    const viewed = new Map(saved.viewed || []);
    document.querySelectorAll('.file-card').forEach(card => {
      const fingerprint = viewed.get(card.dataset.fileKey);
      const unchanged = fingerprint === card.dataset.reviewFingerprint;
      setViewed(card, Boolean(fingerprint && unchanged));
      card.open = !collapsed.has(card.dataset.fileKey) || Boolean(fingerprint && !unchanged);
    });
    document.querySelectorAll('.workspace').forEach(updateViewedProgress);
    for (const [id, top] of saved.navScroll || []) {
      const nav = document.getElementById(id);
      if (nav) nav.scrollTop = top;
    }
    requestAnimationFrame(() => requestAnimationFrame(() => scrollTo(saved.x || 0, saved.y || 0)));
  } catch (_) {
    // The viewer still works when storage is unavailable or stale.
  }
}

restoreUIState();
window.addEventListener('beforeunload', saveUIState);
if (root.dataset.watchEvents) {
  history.scrollRestoration = 'manual';
  const events = new EventSource(root.dataset.watchEvents);
  events.addEventListener('version', event => {
    if (event.data !== root.dataset.version) {
      saveUIState();
      events.close();
      location.reload();
    }
  });
}
history.replaceState(historyView(), '', location.href);

'use strict';
if (!window.toggleGroupClick) {
  const group = '[data-slot=toggle-group]',
    item = '[data-slot=toggle-group-item]';
  const items = (g) => [...g.querySelectorAll(item)].filter((b) => b.closest(group) === g);
  function enabled(b) {
    // A hidden enclosing tab must still have a tab stop when revealed.
    const hidden = b.closest('[hidden],[inert]');
    const fieldset = b.closest('fieldset[disabled]');
    if (fieldset && b.closest(group).contains(fieldset) && b.matches(':disabled')) return false;
    return (
      !b.matches('[disabled],[aria-disabled=true],[data-disabled]') &&
      (!hidden || !b.closest(group).contains(hidden))
    );
  }
  window.toggleGroupClick = function (btn) {
    const g = btn.closest(group);
    if (!g || !enabled(btn)) return;
    if (g.dataset.type === 'single') {
      for (const b of items(g)) b.setAttribute('aria-pressed', b === btn);
    } else btn.setAttribute('aria-pressed', btn.getAttribute('aria-pressed') !== 'true');
  };
  window.mxToggleInit = function (g) {
    if (!g || g.mxToggleReady) return;
    g.mxToggleReady = true;
    let focused,
      index = 0;
    const visible = (b) => !b.matches(':disabled') && b.checkVisibility({ visibilityProperty: true });
    // Responsive CSS can hide a button without a DOM mutation.
    const sizes = new ResizeObserver(sync);
    let observed = [];
    function sync() {
      const all = items(g),
        eligible = all.filter(enabled),
        shown = eligible.filter(visible),
        list = shown.length ? shown : eligible.filter((b) => getComputedStyle(b).display !== 'none');
      if (all.length !== observed.length || all.some((b, i) => observed[i] !== b)) {
        sizes.disconnect();
        for (const b of all) sizes.observe(b);
        observed = all;
      }
      const restore = focused && !g.contains(focused) && document.activeElement === document.body;
      const current =
        list.find((b) => b === document.activeElement) ||
        (restore && list[Math.min(index, list.length - 1)]) ||
        list.find((b) => b === g.mxCurrent) ||
        list.find((b) => b.getAttribute('aria-pressed') === 'true') ||
        list[0];
      if (current) index = list.indexOf(current);
      g.mxCurrent = current;
      for (const b of all) b.tabIndex = b === current ? 0 : -1;
      if (restore) current?.focus();
      focused = list.find((b) => b === document.activeElement);
    }
    sync();
    new MutationObserver(sync).observe(g, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ['disabled', 'aria-disabled', 'data-disabled', 'hidden', 'inert', 'class', 'style'],
    });
    g.addEventListener('focusin', sync);
    // Removal may fire focusout before the mutation observer runs. Keep
    // the previous item through that mutation, but never reclaim a Tab exit.
    g.addEventListener('focusout', (e) => {
      if (e.relatedTarget) focused = null;
      else
        queueMicrotask(() => {
          if (focused === e.target && g.contains(focused) && document.activeElement !== focused)
            focused = null;
        });
    });
    g.addEventListener('keydown', (e) => {
      if (
        e.defaultPrevented ||
        e.isComposing ||
        e.ctrlKey ||
        e.altKey ||
        e.metaKey ||
        e.target.closest(group) !== g
      )
        return;
      const list = items(g).filter(
        (b) => enabled(b) && !b.matches(':disabled') && b.checkVisibility({ visibilityProperty: true }),
      );
      const i = list.indexOf(e.target),
        n = list.length,
        v = g.dataset.orientation === 'vertical';
      if (i < 0) return;
      let d = 0;
      if (e.key === (v ? 'ArrowDown' : 'ArrowRight')) d = 1;
      else if (e.key === (v ? 'ArrowUp' : 'ArrowLeft')) d = -1;
      else if (e.key !== 'Home' && e.key !== 'End') return;
      if (!v && getComputedStyle(g).direction === 'rtl') d = -d;
      e.preventDefault();
      list[e.key === 'Home' ? 0 : e.key === 'End' ? n - 1 : (i + d + n) % n].focus();
      sync();
    });
  };
}
window.mxToggleInit(document.currentScript?.closest('[data-slot=toggle-group]'));

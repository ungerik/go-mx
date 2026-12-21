'use strict';
if (!window.menuKeyNav) {
  const panel =
    '[data-slot=dropdown-menu-content],[data-slot=dropdown-menu-sub-content],[data-slot=context-menu-content],[data-slot=context-menu-sub-content],[data-slot=navigation-menu-content],[data-slot=menubar-content],[data-slot=menubar-sub-content]';
  const trigger =
    '[data-slot=dropdown-menu-trigger],[data-slot=menubar-trigger],[data-slot=navigation-menu-trigger]';
  const item = '[role^=menuitem]';
  // The item's own tabindex is not a nested control.
  function nestedControl(target, i) {
    const control = target.closest(
      'a[href],button,input,select,textarea,summary,[contenteditable],[tabindex],[role=button],[role=link]',
    );
    return control && control !== i && i.contains(control);
  }
  const disabled = (el) =>
    el.matches(':disabled,[aria-disabled=true],[data-disabled]') || el.closest('[inert]');
  const available = (el) => !disabled(el) && el.checkVisibility({ visibilityProperty: true });
  const entries = (p) => [...p.querySelectorAll(item)].filter((i) => i.closest(panel) === p);
  const target = (t) => document.getElementById(t.getAttribute('popovertarget'));
  const opener = (p) =>
    p.mxOpener?.isConnected
      ? p.mxOpener
      : [...document.querySelectorAll('[popovertarget]')].find((t) => target(t) === p);
  const isNav = (p) => p.dataset.slot === 'navigation-menu-content';
  function open(t, { last = false, hover = false } = {}) {
    const p = target(t);
    if (!p || disabled(t)) return;
    p.mxOpener = t;
    p.mxLast = last;
    p.mxHover = hover;
    // A pointer click on a navigation trigger opens natively and keeps focus.
    p.mxKeyboard = !hover;
    if (!p.matches(':popover-open')) p.showPopover({ source: t });
    else if (!hover) focusEntry(p);
  }
  function focusEntry(p) {
    const list = isNav(p) ? [...p.querySelectorAll('a[href],button')] : entries(p);
    (list.filter(available).at(p.mxLast ? -1 : 0) || p).focus();
  }
  window.menuOpen = function (e) {
    const p = e.currentTarget,
      on = e.newState === 'open';
    if (on && e.source) p.mxOpener = e.source;
    const t = opener(p);
    if (t) t.setAttribute('aria-expanded', on);
    if (on && !p.mxHover && (!isNav(p) || p.mxKeyboard)) focusEntry(p);
    if (!on) clearTimeout(p.mxSwitch);
    p.mxLast = p.mxHover = p.mxKeyboard = false;
    p.mxSearch = '';
  };
  function close(p, all) {
    const restore = p.contains(document.activeElement) || document.activeElement === document.body;
    let t;
    do {
      t = opener(p);
      if (p.matches(':popover-open')) p.hidePopover();
      p = t?.closest(panel);
    } while (all && p);
    if (restore && t?.isConnected) t.focus();
  }
  function setChecked(i, checked) {
    i.setAttribute('aria-checked', checked);
    i.firstElementChild.hidden = !checked;
  }
  // Suppress activation before a disabled div's own click handler can run.
  document.addEventListener(
    'click',
    (e) => {
      const i = e.target.closest?.(item);
      if (i?.closest(panel) && disabled(i)) {
        e.preventDefault();
        e.stopPropagation();
      }
    },
    true,
  );
  window.mxMenuClick = function (e) {
    const p = e.currentTarget,
      i = e.target.closest(item);
    if (!i || i.closest(panel) !== p || e.defaultPrevented || disabled(i) || nestedControl(e.target, i))
      return;
    clearTimeout(p.mxSwitch);
    if (i.hasAttribute('popovertarget')) return open(i);
    if (i.role === 'menuitem') return close(p, true);
    if (!i.hasAttribute('data-menu-local')) return;
    if (i.role === 'menuitemcheckbox') setChecked(i, i.getAttribute('aria-checked') !== 'true');
    if (i.role === 'menuitemradio') {
      for (const r of entries(p)) {
        if (
          r.role === 'menuitemradio' &&
          r.hasAttribute('data-menu-local') &&
          r.dataset.radioGroup === i.dataset.radioGroup &&
          r.closest('[role=group]') === i.closest('[role=group]')
        )
          setChecked(r, r === i);
      }
    }
  };
  function horizontal(e, t) {
    const bar = t.closest('[role=menubar],[data-slot=navigation-menu]');
    if (!bar) return;
    const list = [...bar.querySelectorAll(trigger + ',a[href]')].filter(
      (b) =>
        !b.closest(panel) && b.closest('[role=menubar],[data-slot=navigation-menu]') === bar && available(b),
    );
    const d = (e.key === 'ArrowRight') !== (getComputedStyle(bar).direction === 'rtl') ? 1 : -1;
    const next = list[(list.indexOf(t) + d + list.length) % list.length];
    if (!next) return;
    e.preventDefault();
    const p = t.hasAttribute('popovertarget') && target(t);
    const switching = p && p.matches(':popover-open');
    if (switching) p.hidePopover();
    next.focus();
    if (switching && next.matches(trigger)) open(next);
  }
  const ignore = (e) =>
    e.defaultPrevented || e.isComposing || e.ctrlKey || e.metaKey || e.altKey || e.keyCode === 229;
  document.addEventListener('keydown', (e) => {
    if (ignore(e)) return;
    const t = e.target,
      k = e.key;
    if (!t.matches || t.hasAttribute('onkeydown') || disabled(t)) return;
    if (t.matches(trigger + ', [data-slot=navigation-menu-link]') && !t.closest(panel)) {
      if (k === 'ArrowRight' || k === 'ArrowLeft') horizontal(e, t);
      if ((k === 'ArrowDown' || k === 'ArrowUp') && t.matches(trigger)) {
        e.preventDefault();
        open(t, { last: k === 'ArrowUp' });
      }
    }
  });
  window.menuKeyNav = function (e) {
    const p = e.currentTarget,
      t = e.target,
      k = e.key;
    if (ignore(e) || t.closest(panel) !== p || (t !== p && !t.matches(item) && !isNav(p))) return;
    clearTimeout(p.mxSwitch);
    const list = entries(p).filter(available),
      n = list.length,
      index = list.indexOf(t);
    const forward = getComputedStyle(p).direction === 'rtl' ? 'ArrowLeft' : 'ArrowRight';
    if (k === 'Escape') {
      e.preventDefault();
      // Hover leaves focus on the parent. Close only the deepest open child.
      const children = p.querySelectorAll('[data-submenu]:popover-open');
      close(children[children.length - 1] || p, false);
    } else if (isNav(p)) return;
    else if (k === 'Enter' || k === ' ') {
      if (index < 0 || t.matches('a,button,input')) return;
      e.preventDefault();
      if (!e.repeat) t.click();
    } else if (k === 'ArrowLeft' || k === 'ArrowRight') {
      if (k === forward && index >= 0 && t.hasAttribute('popovertarget')) {
        e.preventDefault();
        open(t);
      } else if (k !== forward && p.dataset.submenu) {
        e.preventDefault();
        close(p, false);
      } else if (opener(p)?.matches('[data-slot=menubar-trigger]')) horizontal(e, opener(p));
    } else if (n) {
      let next;
      if (k === 'ArrowDown') next = list[(index + 1) % n];
      else if (k === 'ArrowUp') next = list[index < 0 ? n - 1 : (index + n - 1) % n];
      else if (k === 'Home') next = list[0];
      else if (k === 'End') next = list[n - 1];
      else if (k.length === 1) {
        const c = k.toLocaleLowerCase(),
          now = performance.now();
        const prev = now - p.mxTyped < 600 ? p.mxSearch : '';
        p.mxTyped = now;
        p.mxSearch = prev === c ? c : prev + c;
        const start = Math.max(0, index + (p.mxSearch.length === 1 ? 1 : 0));
        next = list
          .slice(start)
          .concat(list.slice(0, start))
          .find((i) =>
            (i.getAttribute('aria-label') || i.textContent).trim().toLocaleLowerCase().startsWith(p.mxSearch),
          );
      }
      if (next) {
        e.preventDefault();
        next.focus();
      }
    }
  };
  document.addEventListener('pointerout', (e) => {
    const i = e.target.closest?.(item);
    const p = i?.closest(panel);
    if (p && !i.contains(e.relatedTarget)) clearTimeout(p.mxSwitch);
  });
  // Delay switching siblings while the pointer crosses toward a submenu.
  document.addEventListener('pointerover', (e) => {
    if (e.pointerType === 'touch') return;
    const i = e.target.closest?.(item + ',[data-slot=navigation-menu-trigger]');
    const p = e.target.closest?.(panel);
    if (p?.dataset.submenu) clearTimeout(opener(p)?.closest(panel)?.mxSwitch);
    if (i && p && nestedControl(e.target, i)) {
      clearTimeout(p.mxSwitch);
      return;
    }
    if (!i || i.contains(e.relatedTarget) || disabled(i)) return;
    if (i.matches('[data-slot=navigation-menu-trigger]')) {
      if (i.closest('nav')?.querySelector('[data-slot=navigation-menu-content]:popover-open'))
        open(i, { hover: true });
      return;
    }
    if (!p || isNav(p) || i.closest(panel) !== p) return;
    clearTimeout(p.mxSwitch);
    p.mxSwitch = setTimeout(() => {
      if (!i.isConnected || disabled(i) || !p.matches(':popover-open')) return;
      for (const b of entries(p)) {
        if (b !== i && b.hasAttribute('popovertarget') && target(b)?.matches(':popover-open'))
          target(b).hidePopover();
      }
      i.focus();
      if (i.hasAttribute('popovertarget')) open(i, { hover: true });
    }, 150);
  });
}

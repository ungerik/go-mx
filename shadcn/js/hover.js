'use strict';
if (!window.mxHover) {
  function schedule(t, id, delay, show, e) {
    const p = document.getElementById(id);
    if (!p || t.contains(e.relatedTarget)) return;
    clearTimeout(p.mxTimer);
    const apply = () => {
      if (!p.isConnected || document.getElementById(id) !== p) return;
      if (show) {
        if (t.isConnected && !p.matches(':popover-open')) p.showPopover({ source: t });
      } else if (
        p.matches(':popover-open') &&
        !p.matches(':hover,:focus-within') &&
        !p.mxTrigger?.matches(':hover,:focus-within')
      )
        p.hidePopover();
    };
    if (t !== p) p.mxTrigger = t;
    if (show && p.matches(':popover-open')) return;
    if (delay) p.mxTimer = setTimeout(apply, delay);
    else apply();
  }
  window.mxHover = schedule;
  window.tooltipShow = (t, id, e) => schedule(t, id, 0, true, e);
  window.tooltipHide = (t, id, e) => schedule(t, id, 100, false, e);
  window.hoverCardShow = (t, id, d, e) => schedule(t, id, d, true, e);
  window.hoverCardHide = (t, id, d, e) => schedule(t, id, d, false, e);
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      for (const p of document.querySelectorAll('[data-slot=hover-card-content]')) clearTimeout(p.mxTimer);
    }
  });
}

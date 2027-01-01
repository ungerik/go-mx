'use strict';
// Sends the clicks and inputs of an interface to its openui.Handler and morphs
// the response into the page. Needs htmx 2 and Idiomorph.
if (!window.mxOpenUI) {
  window.mxOpenUI = true;
  const ROOT = '[data-mx-openui]';
  const FIELD = '[data-mx-openui-field]';
  const TYPING_DELAY = 300;

  // What is known of an interface, by the id of its root element, which stays
  // the same while the element may be replaced.
  const interfaces = new Map();
  const stateOf = (root) => {
    let state = interfaces.get(root.id);
    if (!state) {
      // dirty holds the fields with a value the server does not have yet, by
      // their tokens, the last change at the end: the one the user changed, because
      // a program can show the same field twice. queue holds the clicks to send, each with the values
      // at its time, and flush asks for a request after the one that is sending.
      state = { dirty: new Map(), queue: [], sending: null, flush: false, timer: 0 };
      interfaces.set(root.id, state);
    }
    return state;
  };

  const tokenOf = (field) => field.dataset.mxOpenuiField;
  const fieldsOf = (root) => root.querySelectorAll(FIELD);

  const valuesOf = (field) => {
    if (!field.matches('input, textarea, select')) {
      return Array.from(field.querySelectorAll('input:checked'), (option) => option.value);
    }
    if (field.type === 'checkbox') return field.checked ? ['true'] : [];
    return [field.value];
  };

  const markDirty = (dirty, token, field) => {
    dirty.delete(token); // a Map keeps the place of a key that is set again
    dirty.set(token, field);
  };

  // take returns the changed fields and their values, to be sent.
  const take = (root, state) => {
    clearTimeout(state.timer);
    state.flush = false;
    const fields = new Map();
    const values = {};
    for (const [token, changed] of state.dirty) {
      const field = root.contains(changed) && tokenOf(changed) === token
        ? changed : Array.from(fieldsOf(root)).find((f) => tokenOf(f) === token);
      if (!field) continue; // it is no longer shown
      fields.set(token, field);
      values['value-' + token] = valuesOf(field);
    }
    state.dirty.clear();
    return { fields, values };
  };

  // isUnsent reports whether the page has a newer value than the server.
  const isUnsent = (state, token) =>
    state.dirty.has(token) || state.queue.some((event) => event.fields.has(token));

  const say = (root, text) => {
    const status = root.querySelector(':scope > [data-mx-openui-status]');
    if (status) status.textContent = text;
  };

  // One request at a time: each is answered with the state after it, so an
  // answer that overtakes another would bring back old values.
  const send = async (id) => {
    const state = interfaces.get(id);
    if (!state || state.sending) return;
    const root = document.getElementById(id);
    if (!root || !root.matches(ROOT)) {
      interfaces.delete(id);
      return;
    }
    const event = state.queue.shift() ?? take(root, state);
    if (!event.action && !event.fields.size) return;
    // The action is always there, so that no input of the page can stand in for it.
    const values = { ...event.values, field: Array.from(event.fields.keys()), action: event.action ?? '' };
    state.sending = event;
    root.setAttribute('aria-busy', 'true');
    let successful = false;
    const done = (event) => {
      if (event.target === root || event.detail.elt === root) successful = event.detail.successful;
    };
    // htmx adds the inputs of a <form> of the page around the interface, which
    // are none of the handler's business. Hidden ones can be a CSRF token.
    const configure = (event) => {
      if (event.target !== root) return;
      for (const { name, type } of root.closest('form')?.elements ?? []) {
        if (name && type !== 'hidden' && !values[name]?.length) delete event.detail.parameters[name];
      }
    };
    document.addEventListener('htmx:configRequest', configure);
    document.addEventListener('htmx:afterRequest', done);
    try {
      await window.htmx.ajax('POST', root.dataset.mxOpenui, {
        source: root,
        target: root,
        swap: 'mx-openui swap:0ms transition:false',
        select: 'unset',
        values,
      });
    } catch {
      successful = false;
    }
    document.removeEventListener('htmx:configRequest', configure);
    document.removeEventListener('htmx:afterRequest', done);
    state.sending = null;
    const current = document.getElementById(id);
    if (!current) {
      interfaces.delete(id);
      return;
    }
    current.removeAttribute('aria-busy');
    // A response without an interface, such as the page of a login the request
    // was redirected to, is a failure too.
    if (!successful || !event.answered) {
      // The values go with the next request. The clicks were made with them in
      // mind, so the user has to repeat those.
      const dirty = new Map();
      for (const fields of [event.fields, ...state.queue.map((e) => e.fields), state.dirty]) {
        for (const [token, field] of fields) markDirty(dirty, token, field);
      }
      state.dirty = dirty;
      state.queue.length = 0;
      state.flush = false;
      say(current, current.dataset.mxOpenuiFailed);
      return;
    }
    if (state.queue.length || state.flush) send(id);
  };

  // changed notes that the user changed a field, and sends it after delay
  // milliseconds, or with the next click if that is null.
  const changed = (target, delay) => {
    const field = target.closest?.(FIELD);
    const root = field?.closest(ROOT);
    if (!root) return;
    const state = stateOf(root);
    markDirty(state.dirty, tokenOf(field), field);
    clearTimeout(state.timer);
    if (delay === null) return;
    state.timer = setTimeout(() => {
      state.flush = !!state.sending;
      send(root.id);
    }, delay);
  };

  document.addEventListener('input', (event) => {
    const field = event.target.closest?.(FIELD);
    if (field) changed(field, 'mxOpenuiLive' in field.dataset ? TYPING_DELAY : null);
  });
  document.addEventListener('change', (event) => changed(event.target, 0));

  document.addEventListener('click', (event) => {
    const button = event.target.closest?.('[data-mx-openui-action]');
    const root = button?.closest(ROOT);
    if (!root || button.disabled) return;
    const state = stateOf(root);
    const action = button.dataset.mxOpenuiAction;
    // A double click must not send a message twice, but may add 1 twice. The
    // server may have answered the first click before the second one.
    if ('mxOpenuiSends' in button.dataset &&
      (event.detail > 1 || state.sending?.action === action || state.queue.some((e) => e.action === action))) return;
    // What the user enters from now on was not there when they clicked.
    state.queue.push({ action, ...take(root, state) });
    send(root.id);
  });

  // Enter in an input clicks the button that sends its form, as in a <form>.
  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Enter' || event.isComposing || event.defaultPrevented) return;
    const field = event.target;
    if (!field.matches?.('input') || !field.closest(ROOT) || !field.closest(FIELD)) return;
    event.preventDefault(); // or it would send a <form> of the page around the interface
    const form = field.dataset.mxOpenuiForm;
    if (!form || event.repeat) return;
    field.closest(ROOT)?.querySelector('[data-mx-openui-sends="' + form + '"]:not(:disabled)')?.click();
  });

  // finish does what the attributes of a new root ask for, once.
  const finish = (root) => {
    const { mxOpenuiFocus: focus, mxOpenuiOpen: open } = root.dataset;
    root.removeAttribute('data-mx-openui-focus');
    root.removeAttribute('data-mx-openui-open');
    if (focus) {
      const field = document.getElementById(focus);
      (field?.matches('input, textarea, select') ? field : field?.querySelector('input'))?.focus();
    }
    for (const url of open ? JSON.parse(open) : []) window.open(url, '_blank', 'noopener,noreferrer');
  };

  const morph = (target, fragment) => {
    const callbacks = {
      // A field with a value that is not sent yet stays as it is, with the
      // cursor and the state of an input method.
      beforeNodeMorphed: (node, next) => {
        const token = node.dataset?.mxOpenuiField;
        if (!token || token !== next.dataset?.mxOpenuiField) return true;
        const root = node.closest(ROOT);
        const state = root && interfaces.get(root.id);
        return !(state && isUnsent(state, token));
      },
    };
    if (!target.matches(ROOT)) {
      return window.Idiomorph.morph(target, fragment, { morphStyle: 'innerHTML', callbacks });
    }
    const next = fragment.querySelector(ROOT);
    if (!next) return [target];
    const id = next.id;
    const sending = interfaces.get(target.id)?.sending;
    if (sending) sending.answered = true;
    const nodes = window.Idiomorph.morph(target, next, { morphStyle: 'outerHTML', callbacks });
    finish(document.getElementById(id));
    return nodes;
  };

  const define = () =>
    window.htmx.defineExtension('mx-openui', {
      isInlineSwap: (style) => style === 'mx-openui',
      handleSwap: (style, target, fragment) => (style === 'mx-openui' ? morph(target, fragment) : false),
    });
  if (window.htmx) define();
  else document.addEventListener('DOMContentLoaded', define);
}

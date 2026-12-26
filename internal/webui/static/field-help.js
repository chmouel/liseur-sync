// Leave native title tooltips in place when popovers are unavailable.
(function () {
  'use strict';

  if (!('showPopover' in HTMLElement.prototype)) return;

  const tip = document.createElement('div');
  tip.className = 'field-help';
  tip.popover = 'manual';
  tip.setAttribute('role', 'tooltip');
  document.body.append(tip);

  // A library refresh or an htmx swap can bring in new labels at any time.
  function helpFor(target) {
    const field = target.labels?.[0] || target.closest('label, legend, input, select, textarea');
    if (!field) return;
    if (field.title) {
      const control = field.control || field;
      if (!control.hasAttribute('aria-description')) control.setAttribute('aria-description', field.title);
      field.dataset.help = field.title;
      field.removeAttribute('title');
    }
    if (field.dataset.help) return field;
  }
  document.querySelectorAll('label[title], legend[title], input[title], select[title], textarea[title]').forEach(helpFor);

  let current, timer, keyboard = false;
  function hide() {
    if (!current) return;
    clearTimeout(timer);
    current = null;
    tip.hidePopover();
  }

  function show(field) {
    const anchor = field.classList.contains('visually-hidden') ? field.control : field;
    if (!anchor?.getClientRects().length) return;
    current = field;
    tip.textContent = field.dataset.help;
    tip.showPopover();
    const box = anchor.getBoundingClientRect();
    const left = Math.min(box.left, document.documentElement.clientWidth - tip.offsetWidth - 8);
    const above = box.top - tip.offsetHeight - 6;
    const top = above >= 8 ? above : Math.min(box.bottom + 6, innerHeight - tip.offsetHeight - 8);
    tip.style.left = Math.max(8, left) + 'px';
    tip.style.top = Math.max(8, top) + 'px';
  }

  document.addEventListener('pointerover', e => {
    if (e.pointerType !== 'mouse') return;
    const field = helpFor(e.target);
    if (!field) return;
    if (field === current) {
      if (tip.matches(':popover-open')) clearTimeout(timer);
      return;
    }
    hide();
    current = field;
    timer = setTimeout(() => show(field), 350);
  });
  document.addEventListener('pointerout', e => {
    if (e.pointerType !== 'mouse' || !current || e.relatedTarget === tip) return;
    if (e.relatedTarget && helpFor(e.relatedTarget) === current) return;
    if (!tip.matches(':popover-open')) return hide();
    clearTimeout(timer);
    timer = setTimeout(hide, 150);
  });
  tip.addEventListener('pointerenter', () => clearTimeout(timer));

  // A tap still activates the label. Holding it requests help instead.
  let held;
  document.addEventListener('pointerdown', e => {
    keyboard = false;
    held = null;
    const field = helpFor(e.target);
    const dismiss = field && field === current && tip.matches(':popover-open');
    hide();
    if (!field || e.pointerType === 'mouse' || !e.isPrimary || e.target.matches('input, select, textarea')) return;
    if (dismiss) {
      held = field;
      return;
    }
    current = field;
    timer = setTimeout(() => {
      held = field;
      show(field);
    }, 450);
  }, true);
  document.addEventListener('pointerup', e => {
    if (e.pointerType !== 'mouse' && !held) hide();
  });
  document.addEventListener('pointercancel', hide);
  document.addEventListener('click', e => {
    if (held?.contains(e.target)) {
      e.preventDefault();
      e.stopPropagation();
      held = null;
    }
  }, true);
  document.addEventListener('focusin', e => {
    const field = helpFor(e.target);
    if (keyboard && field) show(field);
  });
  document.addEventListener('focusout', e => {
    if (keyboard && current && helpFor(e.target) === current) hide();
  });
  document.addEventListener('keydown', e => {
    keyboard = true;
    held = null;
    if (e.key === 'Escape' && tip.matches(':popover-open')) {
      e.preventDefault();
      e.stopPropagation();
    }
    hide();
  }, true);
  document.addEventListener('scroll', hide, true);
  window.addEventListener('resize', hide);
})();

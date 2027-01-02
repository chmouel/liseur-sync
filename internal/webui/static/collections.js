(() => {
  const page = document.querySelector('.collections');
  if (!page) return;
  page.classList.add('collections-ready');

  function problem(form, message, reload = false) {
    form.querySelector('[role=alert]')?.remove();
    const alert = document.createElement('p');
    alert.className = 'error';
    alert.setAttribute('role', 'alert');
    alert.textContent = message;
    if (reload) {
      const link = document.createElement('a');
      link.href = location.href;
      link.textContent = 'Reload';
      alert.append(' ', link);
    }
    form.prepend(alert);
    alert.scrollIntoView({block: 'center'});
  }

  if (new URLSearchParams(location.search).get('notice') === 'removed') page.querySelector('#books')?.focus();

  const order = page.querySelector('[data-order]');
  if (order) {
    const rows = () => [...order.querySelectorAll('.collection-row')];
    function boundaries() {
      const list = rows();
      list.forEach((row, i) => {
        row.querySelector('[data-move=up]').disabled = i === 0;
        row.querySelector('[data-move=down]').disabled = i === list.length - 1;
      });
    }
    let drag;
    function dragFrame() {
      const {row, y} = drag;
      const bottom = Math.min(innerHeight, order.querySelector('.collection-dock').getBoundingClientRect().top);
      if (y < 70 || y > bottom - 40) window.scrollBy(0, y < 70 ? -10 : 10);
      const above = row.previousElementSibling;
      const below = row.nextElementSibling;
      const midpoint = item => item.getBoundingClientRect().top + item.offsetHeight / 2;
      if (above?.matches('.collection-row') && y < midpoint(above)) above.before(row);
      else if (below?.matches('.collection-row') && y > midpoint(below)) below.after(row);
      drag.frame = requestAnimationFrame(dragFrame);
    }
    order.addEventListener('pointerdown', event => {
      if (drag || event.button !== 0 || !event.target.closest('.drag-handle')) return;
      const row = event.target.closest('.collection-row');
      drag = {row, next: row.nextElementSibling, id: event.pointerId, y: event.clientY};
      order.setPointerCapture(event.pointerId);
      row.classList.add('dragging');
      dragFrame();
    });
    order.addEventListener('pointermove', event => {
      if (drag?.id === event.pointerId) drag.y = event.clientY;
    });
    function endDrag(event) {
      if (drag?.id !== event.pointerId) return;
      const {row, next, frame} = drag;
      cancelAnimationFrame(frame);
      drag = null;
      if (event.type !== 'pointerup') next.before(row);
      row.classList.remove('dragging');
      boundaries();
      announce(row);
    }
    for (const type of ['pointerup', 'pointercancel', 'lostpointercapture']) order.addEventListener(type, endDrag);
    function announce(row) {
      order.querySelector('[role=status]').textContent = 'Position ' + (rows().indexOf(row) + 1) + ' of ' + rows().length;
    }
    boundaries();
    order.addEventListener('click', event => {
      const button = event.target.closest('[data-move]');
      if (!button) return;
      const row = button.closest('.collection-row');
      if (button.dataset.move === 'up') row.previousElementSibling.before(row);
      else row.nextElementSibling.after(row);
      boundaries();
      (button.disabled ? row.querySelector('button:enabled') : button)?.focus();
      announce(row);
    });
  }

  const destination = page.querySelector('[data-destination]');
  if (destination) {
    const form = destination.closest('form');
    const select = form.elements.destination;
    select.addEventListener('change', () => {
      destination.textContent = select.selectedOptions[0].textContent;
      form.elements.confirm.checked = false;
    });
  }

  const bulk = page.querySelector('[data-bulk]');
  if (bulk) {
    const {change, destination, confirm} = bulk.elements;
    const fresh = bulk.elements.namedItem('new');
    const boxes = [...bulk.querySelectorAll('[name=work]')];
    const apply = bulk.querySelector('.primary');
    function update() {
      const count = boxes.filter(box => box.checked).length;
      const remove = change.value === 'remove';
      const target = bulk.querySelector('[data-target]');
      target.hidden = target.disabled = remove || !change.value;
      bulk.querySelector('[data-confirm]').hidden = !remove;
      bulk.querySelector('[data-count]').textContent = count + ' selected';
      bulk.querySelector('[data-number]').textContent = count + (count === 1 ? ' book' : ' books');
      confirm.required = remove;
      bulk.querySelector('[data-choose]').hidden = !count || !!change.value;
      apply.hidden = count > 0 && !change.value;
      apply.disabled = !count || !change.value || (remove ? !confirm.checked : !destination.value && !fresh.value.trim());
      apply.textContent = {copy:'Copy', move:'Move', remove:'Remove'}[change.value] || 'Apply';
    }
    bulk.addEventListener('input', event => {
      if (event.target !== confirm) confirm.checked = false;
      if (event.target === fresh && fresh.value.trim()) destination.value = '';
      if (event.target === destination && destination.value) fresh.value = '';
      update();
    });
    for (const button of bulk.querySelectorAll('[data-all], [data-clear]')) {
      button.addEventListener('click', () => {
        for (const box of boxes) box.checked = button.hasAttribute('data-all');
        confirm.checked = false;
        update();
      });
    }
    update();
  }

  const picker = page.querySelector('[data-collection-picker]');
  const selected = new Set();
  if (picker) {
    const search = page.querySelector('.collection-search');
    const clear = picker.querySelector('[data-clear]');
    const inputs = () => picker.querySelectorAll('input[name=book]');
    function update() {
      picker.querySelector('[data-count]').textContent = selected.size + ' selected';
      clear.hidden = !selected.size;
      const target = picker.querySelector('fieldset');
      picker.querySelector('.primary').disabled = !selected.size ||
        (target && !target.querySelector(':checked') && !target.querySelector('[name=new]').value.trim());
    }
    for (const box of inputs()) if (box.checked) selected.add(box.value);
    update();
    picker.addEventListener('input', event => {
      const box = event.target;
      if (box.name === 'book') {
        if (box.checked) selected.add(box.value);
        else selected.delete(box.value);
      }
      update();
    });
    clear.addEventListener('click', () => {
      selected.clear();
      for (const box of inputs()) box.checked = false;
      update();
      search.querySelector('input[type=search]').focus();
    });

    let pending;
    async function results(url) {
      pending?.abort();
      pending = new AbortController();
      try {
        const response = await fetch(url, {signal: pending.signal});
        const doc = new DOMParser().parseFromString(await response.text(), 'text/html');
        const next = doc.querySelector('[data-results]');
        if (!response.ok || !next) throw new Error();
        picker.querySelector('[data-results]').replaceWith(next);
        for (const box of inputs()) box.checked = selected.has(box.value);
        next.tabIndex = -1;
        next.focus();
        search.scrollIntoView({block: 'center'});
      } catch (e) {
        if (e.name !== 'AbortError') problem(picker, 'Could not load books. Try searching again.');
      }
    }
    search.addEventListener('submit', event => {
      event.preventDefault();
      results('collections?' + new URLSearchParams(new FormData(search)));
    });
    picker.addEventListener('click', event => {
      const link = event.target.closest('.collection-pages a');
      if (!link) return;
      event.preventDefault();
      results(link.href);
    });
  }

  // Keep the form and pending selections intact on validation or sync errors.
  page.addEventListener('submit', async event => {
    const form = event.target;
    if (form.method !== 'post' || form.getAttribute('action') !== 'collections') return;
    event.preventDefault();
    const data = new FormData(form, event.submitter);
    if (form === picker) {
      if (selected.size > 500) return problem(form, 'Select up to 500 books at a time.');
      data.delete('book');
      for (const id of selected) data.append('book', id);
    }
    event.submitter.disabled = true;
    try {
      const response = await fetch('collections', {method: 'POST', headers: {'X-Collection-Form': '1'}, body: new URLSearchParams(data)});
      if (response.status === 204 || response.redirected) {
        const destination = new URL(response.redirected ? response.url : response.headers.get('Location'), location.href);
        if (destination.href === location.href) location.reload();
        else location.assign(destination);
        return;
      }
      problem(form, await response.text(), [409, 404].includes(response.status));
    } catch {
      problem(form, 'Could not reach the server. Check your connection and try again.');
    }
    event.submitter.disabled = false;
  });
})();

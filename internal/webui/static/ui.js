// The web UI's only script. It is a separate file rather than a tag in
// the page so that /ui can carry a Content-Security-Policy with no
// 'unsafe-inline' anywhere: everything that executes here is served
// from this origin, and a description or a title that manages to smuggle
// markup past the sanitizer still cannot run.
//
// It is also, deliberately, very little. Every page works without it —
// the shortcuts are shortcuts, the library picker keeps its submit
// button behind <noscript>, and the card menus are <details> elements
// that open on their own. This file only makes those things nicer.

(function () {
  'use strict';

  // Keep the links inline when native popovers are unavailable.
  const sections = document.getElementById('sections');
  if (sections && 'popover' in sections) {
    const narrow = window.matchMedia('(max-width: 60em)');
    const phone = window.matchMedia('(max-width: 38em)');
    const account = document.querySelector('.account');
    const logout = account.querySelector('.logout');
    function layoutSections() {
      sections.toggleAttribute('popover', narrow.matches);
      (phone.matches ? sections : account).append(logout);
    }
    layoutSections();
    narrow.addEventListener('change', layoutSections);
    phone.addEventListener('change', layoutSections);
  }

  // Keep the selected settings tabs visible on narrow screens.
  document.querySelectorAll('.settings-tabs, .settings-subnav').forEach(function (nav) {
    const active = nav.querySelector('[aria-current="page"]');
    if (active && nav.scrollWidth > nav.clientWidth) {
      const tab = active.getBoundingClientRect();
      nav.scrollLeft += tab.left - nav.getBoundingClientRect().left - (nav.clientWidth - tab.width) / 2;
    }
  });

  // Native dialogs provide focus trapping and Escape handling without
  // adding another UI dependency. Keep the inline form visible when a
  // browser cannot provide that primitive.
  const dialogSupported = typeof HTMLDialogElement !== 'undefined' &&
    typeof HTMLDialogElement.prototype.showModal === 'function';
  if (dialogSupported) document.documentElement.classList.add('dialog-supported');

  function openDialog(id) {
    const dialog = document.getElementById(id);
    if (!dialog) return;
    if (typeof dialog.showModal === 'function') {
      if (!dialog.open) dialog.showModal();
      // showModal's own focusing lands on the first control, which in
      // these dialogs is the Close button. They were opened to fill a
      // form in; the native return of focus on close is already right.
      const field = dialog.querySelector('input:not([type="hidden"]), select, textarea');
      if (field) field.focus();
    }
  }

  document.addEventListener('click', function (e) {
    const trigger = e.target.closest && e.target.closest('[data-dialog-open]');
    if (!trigger) return;
    openDialog(trigger.dataset.dialogOpen);
  });

  if (dialogSupported) {
    document.querySelectorAll('dialog[data-auto-open]').forEach(function (dialog) {
      openDialog(dialog.id);
      if (window.history && window.history.replaceState && window.URL) {
        const url = new URL(window.location.href);
        if (url.searchParams.get('onboarding') === 'folder') {
          url.searchParams.delete('onboarding');
          window.history.replaceState({}, document.title, url.toString());
        }
      }
    });
  }

  document.addEventListener('change', function (e) {
    if (e.target.matches('.reading-language select')) e.target.form.requestSubmit();
  });
  window.addEventListener('pageshow', function (e) {
    if (e.persisted && document.querySelector('.reading-language')) location.reload();
  });

  // The same links reveal inline forms when modal dialogs aren't available.
  if (dialogSupported) {
    document.querySelectorAll('.series-head a[href^="#"]').forEach(trigger => {
      const panel = document.getElementById(trigger.hash.slice(1));
      const dialog = document.createElement('dialog');
      dialog.className = 'folder-dialog';
      dialog.id = panel.id + '-dialog';
      dialog.setAttribute('aria-labelledby', panel.getAttribute('aria-labelledby'));
      trigger.setAttribute('aria-haspopup', 'dialog');
      trigger.addEventListener('click', e => {
        if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
        e.preventDefault();
        const menu = trigger.closest('details.bookmenu');
        if (menu) menu.open = false;
        // The menu item is now hidden. Return focus to the visible trigger.
        (menu ? menu.querySelector('summary') : trigger).focus();
        panel.replaceWith(dialog);
        dialog.append(panel);
        openDialog(dialog.id);
      });
      panel.querySelector('.dialog-close').addEventListener('click', e => {
        if (!dialog.open) return;
        e.preventDefault();
        dialog.close();
      });
      dialog.addEventListener('close', () => dialog.replaceWith(panel));
    });
  }

  // The picker remains an inline form without dialog support. Keep the
  // same controls for both presentations so only one consent can be sent.
  document.addEventListener('click', function (e) {
    if (e.target.closest('#edition-link a')) document.getElementById('languages').open = true;
    const trigger = e.target.closest('.edition-picker > summary');
    if (!trigger || !dialogSupported) return;
    e.preventDefault();
    const picker = trigger.parentNode;
    const form = picker.querySelector('form');
    const dialog = document.createElement('dialog');
    dialog.className = 'folder-dialog edition-dialog';
    dialog.setAttribute('aria-labelledby', 'edition-heading');
    document.body.append(dialog);
    dialog.append(form);
    const close = form.querySelector('.edition-close');
    const submit = form.querySelector('button[type="submit"]');
    const original = submit.textContent;
    const search = form.querySelector('input[type="search"]');
    const consent = form.elements.consent;
    const output = form.querySelector('output');
    function update() {
      const chosen = Array.from(form.querySelectorAll('input[name="language"]:checked'));
      if (output) output.textContent = chosen.map(input => input.parentNode.textContent.trim()).join(', ');
      submit.disabled = !consent.checked || (search && !chosen.length);
      submit.textContent = chosen.length > 1 ? 'Queue ' + chosen.length + ' languages' : original;
    }
    function filter() {
      const query = search.value.trim().toLowerCase();
      form.querySelectorAll('.edition-options label').forEach(label => {
        label.hidden = !label.textContent.toLowerCase().includes(query);
      });
    }
    if (search) {
      search.parentNode.hidden = false;
      search.oninput = filter;
      search.onkeydown = event => { if (event.key === 'Enter') event.preventDefault(); };
      filter();
    }
    form.onchange = event => {
      if (event.target !== consent && event.target !== search) consent.checked = false;
      update();
    };
    close.hidden = false;
    close.onclick = () => dialog.close();
    dialog.onclose = () => {
      form.reset();
      submit.textContent = original;
      picker.append(form);
      dialog.remove();
    };
    update();
    dialog.showModal();
  });
  document.addEventListener('htmx:beforeSwap', function (e) {
    if (e.detail.target?.id === 'languages' && document.querySelector('.edition-dialog[open]')) {
      e.preventDefault();
    }
  });

  // "/" puts the cursor in the search box.
  document.addEventListener('keydown', function (e) {
    const active = document.activeElement;
    const tag = active && active.tagName;
    if (e.key === '/' && tag !== 'INPUT' && tag !== 'TEXTAREA' &&
      !(active && active.isContentEditable)) {
      const input = document.querySelector('form input[type="search"]:not(.edition-search input)');
      if (input) {
        e.preventDefault();
        input.focus();
      }
    }
  });

  // Choosing a library, or a span on the insights page, goes there at once.
  // Without this the forms still work — their <noscript> buttons submit
  // them — so this is the same behaviour the onchange attribute used to
  // give, minus the attribute the CSP now refuses.
  const goOnChange = ['folder-pick', 'span-pick', 'sort-pick'];
  document.addEventListener('change', function (e) {
    const select = e.target;
    if (!select || !select.form) return;
    if (select.id === 'book-reading-status') {
      if (select.value === 'unread' && !window.confirm('Mark unread and reset your synced reading position?')) {
        select.form.reset();
        return;
      }
      select.form.requestSubmit();
      return;
    }
    if (goOnChange.indexOf(select.id) !== -1) {
      select.form.submit();
      return;
    }
    if (select.id === 'group-series-toggle') {
      select.form.requestSubmit();
    }
  });

  const information = document.querySelector('.book-information');
  if (information && window.matchMedia('(max-width: 42em)').matches) {
    information.open = false;
  }

  const description = document.getElementById('book-description');
  if (description) {
    const toggle = description.nextElementSibling;
    function expand(expanded) {
      description.classList.toggle('collapsed', !expanded);
      toggle.setAttribute('aria-expanded', String(expanded));
      toggle.textContent = expanded ? 'Show less' : 'Read more';
    }
    expand(false);
    new ResizeObserver(function () {
      toggle.hidden = description.classList.contains('collapsed') &&
        description.scrollHeight <= description.clientHeight;
    }).observe(description);
    toggle.addEventListener('click', () => expand(description.classList.contains('collapsed')));
    // A keyboard user can tab into a link beyond the visible lines.
    description.addEventListener('focusin', () => expand(true));
  }

  // A book's ⋯ menu is a <details>: it opens without any of this. These
  // make it behave like a menu once open: one at a time, and closed by
  // Escape or a click anywhere else.
  function closeMenus(except) {
    document.querySelectorAll('details.bookmenu[open]').forEach(function (d) {
      if (d !== except) d.open = false;
    });
  }
  document.addEventListener('toggle', function (e) {
    const d = e.target;
    if (d && d.matches && d.matches('details.bookmenu') && d.open) closeMenus(d);
  }, true);
  document.addEventListener('click', function (e) {
    const inside = e.target.closest && e.target.closest('details.bookmenu');
    if (inside && inside.classList.contains('book-add-menu') && e.target.closest('.menu a')) {
      inside.open = false;
      return;
    }
    closeMenus(inside);
  });
  // Tabbing out closes it. A null relatedTarget is a click that focused
  // nothing (Safari does not focus links), which the click handler owns.
  document.addEventListener('focusout', function (e) {
    const menu = e.target.closest && e.target.closest('details.bookmenu[open]');
    const next = e.relatedTarget;
    if (menu && next && !menu.contains(next)) menu.open = false;
  });
  document.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape') return;
    const open = document.querySelector('details.bookmenu[open]');
    if (!open) return;
    const hadFocus = open.contains(document.activeElement);
    open.open = false;
    if (hadFocus) open.querySelector('summary').focus();
  });

  // The heatmap opens at its far end: the reader came to see how this
  // week went, not how last January did.
  document.querySelectorAll('[data-scroll-end]').forEach(function (el) {
    el.scrollLeft = el.scrollWidth;
  });

  // The worker is scoped to the data-free offline shelf only. The
  // runtime-relative base keeps registration under a reverse-proxy prefix.
  const pwaBase = document.body && document.body.dataset.pwaBase;
  if (pwaBase && navigator.storage?.persist) {
    navigator.storage.persist().catch(function () {});
  }
  if (pwaBase && 'serviceWorker' in navigator) {
    navigator.serviceWorker.register(pwaBase + 'sw.js', { scope: pwaBase })
      .catch(function (err) {
        console.warn('offline shelf could not be installed', err);
      });
  }

  // A shown-once secret (token, pairing code, capability URL) is
  // otherwise only recoverable by drag-selecting text that a long
  // random string forces to wrap (word-break: break-all), which is
  // exactly how a stray space or newline gets included in what a user
  // pastes elsewhere. This copies the exact text content instead.
  document.addEventListener('click', function (e) {
    const btn = e.target.closest && e.target.closest('.copy-btn');
    if (!btn) return;
    const target = document.getElementById(btn.dataset.copyFor);
    if (!target || !navigator.clipboard) return;
    const original = btn.dataset.copyLabel || btn.textContent;
    btn.dataset.copyLabel = original;
    const flash = function (text) {
      // One timer per button: a second click inside the window
      // restarts the countdown rather than racing the first one, and a
      // button an htmx swap has since replaced is left alone.
      clearTimeout(btn._copyTimer);
      btn.textContent = text;
      btn._copyTimer = setTimeout(function () {
        if (btn.isConnected) btn.textContent = original;
      }, 1500);
    };
    navigator.clipboard.writeText(target.textContent).then(function () {
      flash('Copied');
    }, function () {
      flash('Copy failed');
    });
  });

  // The settings form's "use the example prompt" button. The example
  // lives on the button because the page's policy is script-src 'self':
  // there is nowhere to write it inline, and it is the server's text
  // rather than this file's.
  document.addEventListener('click', function (e) {
    const btn = e.target.closest && e.target.closest('.prompt-example');
    if (!btn) return;
    const field = document.getElementById(btn.dataset.promptTarget);
    if (!field) return;
    field.value = btn.dataset.prompt || '';
    field.focus();
  });

  // hx-confirm only asks its question on requests htmx issues. On a
  // plain form — and every destructive form here is one — the
  // attribute asked nothing and the submit went straight through. Ask
  // it for them, and once a form is definitely going, take its
  // submitter away: a second click on a delete is a second delete.
  // htmx-managed forms are left to htmx, which asks and locks on its
  // own (hx-confirm, hx-disabled-elt).
  document.addEventListener('submit', function (e) {
    const form = e.target;
    if (!(form instanceof HTMLFormElement)) return;
    if (form.closest('[hx-post],[hx-get],[hx-put],[hx-patch],[hx-delete]')) return;
    const question = e.submitter?.getAttribute('hx-confirm') || form.getAttribute('hx-confirm');
    if (question && !window.confirm(question)) {
      e.preventDefault();
      return;
    }
    // Defer past every other submit listener: one that vetoes (the
    // offline sign-out check can) must not leave a dead button behind.
    const submitter = e.submitter;
    setTimeout(function () {
      if (e.defaultPrevented) return;
      if (submitter) submitter.disabled = true;
      form.classList.add('working');
      if (form.classList.contains('upload')) {
        const status = form.querySelector('.uploadstatus');
        if (status) status.textContent = 'Sending. A large book can take a moment.';
      }
    }, 0);
  });

  // An htmx fragment request follows a redirect invisibly, so an
  // expired session would paste the sign-in page into whichever small
  // region asked. Take the whole page there instead.
  document.addEventListener('htmx:beforeSwap', function (e) {
    const url = e.detail && e.detail.xhr && e.detail.xhr.responseURL;
    if (!url) return;
    if (new URL(url).pathname.endsWith('/login')) {
      e.preventDefault();
      window.location.assign(url);
    }
  });

  // A fragment request that failed swaps nothing — correctly, the form
  // stays exactly as the reader left it — but without this they are
  // told nothing at all. One message, the same for everything that
  // asks, said where it cannot be missed.
  function htmxTrouble(e) {
    let region = document.getElementById('htmx-trouble');
    if (!region) {
      region = document.createElement('p');
      region.id = 'htmx-trouble';
      region.className = 'flash-error';
      region.setAttribute('role', 'alert');
      document.body.appendChild(region);
    }
    const status = e.detail && e.detail.xhr && e.detail.xhr.status;
    region.textContent = 'That change could not be made' +
      (status ? ' (the server answered ' + status + ')' : '') +
      '. Nothing on this page changed — please try again.';
    clearTimeout(region._troubleTimer);
    region._troubleTimer = setTimeout(function () { region.remove(); }, 8000);
  }
  document.addEventListener('htmx:responseError', htmxTrouble);
  document.addEventListener('htmx:sendError', htmxTrouble);

  document.addEventListener('click', function (e) {
    const shortcut = e.target.closest?.('[data-ebook-query]');
    if (!shortcut || !window.htmx || e.defaultPrevented || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    const input = shortcut.closest('.abs-panel')?.querySelector('input[type="search"][name="q"]');
    if (!input?.form) return;
    e.preventDefault();
    input.value = shortcut.dataset.ebookQuery;
    input.focus({ preventScroll: true });
    input.form.requestSubmit();
  });

  // A scan holds its answer until the pass is done — up to two
  // minutes. The spinner is visual; this says the same fact to a
  // screen reader. The finishing word comes from the page the scan
  // redirects back to.
  document.addEventListener('htmx:beforeRequest', function (e) {
    const form = e.target.closest && e.target.closest('.scanform');
    if (!form) return;
    const say = form.querySelector('.scansay');
    if (say) say.textContent = 'Scanning. This can take a minute.';
  });

  // Multi-file drag and drop upload coordinator for library upload dialog.
  (function initUploadDialog() {
    const dialog = document.getElementById('upload-dialog');
    const form = document.getElementById('upload-dialog-form');
    const dropzone = document.getElementById('upload-dropzone');
    const fileInput = document.getElementById('upload-dialog-file');
    const queue = document.getElementById('upload-queue');
    const queueList = document.getElementById('upload-queue-list');
    const queueCount = document.getElementById('upload-queue-count');
    const clearBtn = document.getElementById('upload-queue-clear');
    const submitBtn = document.getElementById('upload-dialog-submit');
    const statusSpan = form ? form.querySelector('.uploadstatus') : null;

    if (!dialog || !form || !dropzone || !fileInput) return;

    let queuedFiles = [];
    let isUploading = false;

    function formatBytes(bytes) {
      if (!bytes || bytes <= 0) return '0 B';
      if (bytes < 1024) return bytes + ' B';
      if (bytes < 1048576) return (bytes / 1024).toFixed(1) + ' KB';
      return (bytes / 1048576).toFixed(1) + ' MB';
    }

    function updateQueueUI() {
      fileInput.required = queuedFiles.length === 0;
      if (queuedFiles.length === 0) {
        if (queue) queue.hidden = true;
        if (queueList) queueList.innerHTML = '';
        if (submitBtn) {
          submitBtn.textContent = 'Send a book';
          submitBtn.disabled = false;
        }
        fileInput.value = '';
        return;
      }

      if (queue) queue.hidden = false;
      if (queueCount) {
        queueCount.textContent = queuedFiles.length === 1
          ? '1 book selected'
          : queuedFiles.length + ' books selected';
      }

      if (submitBtn && !isUploading) {
        submitBtn.textContent = queuedFiles.length === 1
          ? 'Upload 1 book'
          : 'Upload ' + queuedFiles.length + ' books';
        submitBtn.disabled = false;
      }

      if (queueList) {
        queueList.innerHTML = '';
        queuedFiles.forEach(function (item, index) {
          const li = document.createElement('li');
          li.className = 'upload-queue-item' + (item.status ? ' ' + item.status : '');

          const nameSpan = document.createElement('span');
          nameSpan.className = 'upload-item-name';
          nameSpan.textContent = item.file.name;
          nameSpan.title = item.file.name;

          const sizeSpan = document.createElement('span');
          sizeSpan.className = 'upload-item-size muted';
          sizeSpan.textContent = formatBytes(item.file.size);

          const statusBadge = document.createElement('span');
          statusBadge.className = 'upload-item-badge';
          if (item.status === 'uploading') {
            statusBadge.textContent = 'Uploading…';
          } else if (item.status === 'done') {
            statusBadge.textContent = item.duplicate ? 'Duplicate' : 'Added';
          } else if (item.status === 'error') {
            statusBadge.textContent = item.error || 'Failed';
          } else {
            statusBadge.textContent = 'Ready';
          }

          li.appendChild(nameSpan);
          li.appendChild(sizeSpan);
          li.appendChild(statusBadge);

          if (!isUploading && item.status !== 'done') {
            const removeBtn = document.createElement('button');
            removeBtn.type = 'button';
            removeBtn.className = 'upload-item-remove';
            removeBtn.setAttribute('aria-label', 'Remove ' + item.file.name);
            removeBtn.textContent = '×';
            removeBtn.addEventListener('click', function (e) {
              e.stopPropagation();
              e.preventDefault();
              queuedFiles.splice(index, 1);
              updateQueueUI();
            });
            li.appendChild(removeBtn);
          }

          queueList.appendChild(li);
        });
      }
    }

    function addFiles(files) {
      if (!files || files.length === 0) return;
      for (let i = 0; i < files.length; i++) {
        const file = files[i];
        const exists = queuedFiles.some(function (q) {
          return q.file.name === file.name && q.file.size === file.size;
        });
        if (!exists) {
          queuedFiles.push({ file: file, status: 'ready' });
        }
      }
      updateQueueUI();
    }

    ['dragenter', 'dragover'].forEach(function (eventName) {
      dropzone.addEventListener(eventName, function (e) {
        e.preventDefault();
        e.stopPropagation();
        dropzone.classList.add('dragover');
      });
    });

    ['dragleave', 'dragend', 'drop'].forEach(function (eventName) {
      dropzone.addEventListener(eventName, function (e) {
        e.preventDefault();
        e.stopPropagation();
        dropzone.classList.remove('dragover');
      });
    });

    dropzone.addEventListener('drop', function (e) {
      if (e.dataTransfer && e.dataTransfer.files) {
        addFiles(e.dataTransfer.files);
      }
    });

    fileInput.addEventListener('change', function () {
      if (fileInput.files) {
        addFiles(fileInput.files);
      }
    });

    if (clearBtn) {
      clearBtn.addEventListener('click', function (e) {
        e.preventDefault();
        if (isUploading) return;
        queuedFiles = [];
        if (statusSpan) statusSpan.textContent = '';
        updateQueueUI();
      });
    }

    form.addEventListener('submit', async function (e) {
      if (queuedFiles.length === 0) {
        if (fileInput.files && fileInput.files.length > 0) {
          addFiles(fileInput.files);
        } else {
          e.preventDefault();
          return;
        }
      }

      e.preventDefault();
      e.stopPropagation();
      if (isUploading) return;
      isUploading = true;
      if (submitBtn) submitBtn.disabled = true;

      const uploadURL = form.action;
      let successCount = 0;
      let errorCount = 0;

      for (let i = 0; i < queuedFiles.length; i++) {
        const item = queuedFiles[i];
        if (item.status === 'done') {
          successCount++;
          continue;
        }

        item.status = 'uploading';
        updateQueueUI();
        if (statusSpan) {
          statusSpan.textContent = 'Uploading ' + (i + 1) + ' of ' + queuedFiles.length + '…';
        }

        try {
          const fd = new FormData();
          fd.append('file', item.file, item.file.name);
          const resp = await fetch(uploadURL, {
            method: 'POST',
            body: fd,
            headers: { 'Accept': 'application/json' },
          });

          if (resp.ok) {
            const data = await resp.json().catch(function () { return {}; });
            item.status = 'done';
            item.duplicate = !!data.duplicate;
            successCount++;
          } else {
            const data = await resp.json().catch(function () { return {}; });
            item.status = 'error';
            item.error = data.error || 'Rejected by server';
            errorCount++;
          }
        } catch (err) {
          item.status = 'error';
          item.error = 'Network error';
          errorCount++;
        }

        updateQueueUI();
      }

      isUploading = false;
      if (statusSpan) {
        if (errorCount === 0) {
          statusSpan.textContent = 'Finished! Added ' + successCount + ' book' + (successCount === 1 ? '' : 's') + '.';
        } else {
          statusSpan.textContent = 'Uploaded ' + successCount + ', ' + errorCount + ' failed.';
        }
      }

      if (submitBtn) {
        submitBtn.textContent = 'Done';
        submitBtn.disabled = false;
      }

      if (successCount > 0) {
        setTimeout(function () {
          window.location.reload();
        }, 1200);
      }
    });
  })();

  const series = document.getElementById('series-assign');
  if (series) {
    function focusSeries() {
      const field = series.querySelector('[aria-invalid]') || series.querySelector('input[name="name"]');
      (field || document.querySelector('.series-edit')).focus({ preventScroll: true });
    }

    // All rows share the same list, including rows added after the form loaded.
    function closeChoices() {
      const field = series.querySelector('[aria-expanded="true"]');
      if (!field) return;
      const list = series.querySelector('#series-choices');
      field.setAttribute('aria-expanded', 'false');
      field.removeAttribute('aria-activedescendant');
      list.hidden = true;
      field.form.append(list);
    }

    function highlight(field, option) {
      const list = series.querySelector('#series-choices');
      list.querySelector('[aria-selected="true"]')?.setAttribute('aria-selected', 'false');
      field.removeAttribute('aria-activedescendant');
      if (!option) return;
      option.setAttribute('aria-selected', 'true');
      field.setAttribute('aria-activedescendant', option.id);
      option.scrollIntoView({ block: 'nearest' });
    }

    function showChoices(field, filter) {
      const list = series.querySelector('#series-choices');
      const name = field.value.trim().replace(/\s+/g, ' ');
      const key = name.toLowerCase();
      const create = list.querySelector('#series-create');
      let selected;
      for (const option of list.children) {
        if (option === create) continue;
        const label = option.firstElementChild.textContent.trim().replace(/\s+/g, ' ').toLowerCase();
        option.hidden = filter && !label.includes(key);
        if (label === key) selected = option;
      }
      create.hidden = !name || !!selected;
      create.firstElementChild.textContent = name;
      if (list.hidden) field.closest('.assignrow').append(list);
      field.setAttribute('aria-expanded', 'true');
      list.hidden = false;
      list.scrollTop = 0;
      highlight(field, selected);
    }

    function chooseSeries(option) {
      const field = series.querySelector('[aria-expanded="true"]');
      field.value = option.firstElementChild.textContent;
      closeChoices();
      field.focus();
    }

    series.addEventListener('input', function (e) {
      if (e.target.matches('[role=combobox]')) showChoices(e.target, true);
    });
    series.addEventListener('mousedown', function (e) {
      if (e.target.closest('.series-browse, #series-choices')) e.preventDefault();
    });
    series.addEventListener('focusout', function (e) {
      if (e.target.name === 'name') closeChoices();
    });

    // Only the series editor returns a complete, correctable form on 400.
    series.addEventListener('htmx:beforeSwap', function (e) {
      if (e.detail.target === series && e.detail.xhr.status === 400) {
        e.detail.shouldSwap = true;
        e.detail.isError = false;
      }
    });
    series.addEventListener('htmx:afterSettle', function (e) {
      if (e.detail.target !== series) return;
      if (series.querySelector('form')) {
        document.getElementById('collection-assign')?.replaceChildren();
      }
      focusSeries();
      const notice = document.querySelector('.series-notice');
      if (notice) setTimeout(() => notice.remove(), 4000);
    });

    series.addEventListener('click', function (e) {
      const field = e.target.closest('.series-picker')?.querySelector('[role=combobox]');
      const option = e.target.closest('[role="option"]');
      if (option) {
        chooseSeries(option);
      } else if (field) {
        if (field.getAttribute('aria-expanded') === 'true' && e.target.closest('button')) {
          closeChoices();
        } else {
          field.focus();
          showChoices(field, false);
        }
      } else if (e.target.closest('.series-cancel')) {
        e.preventDefault();
        if (series.querySelector('form.htmx-request')) return;
        series.replaceChildren();
        focusSeries();
      } else if (e.target.closest('.series-add')) {
        const row = series.querySelector('template').content.firstElementChild.cloneNode(true);
        series.querySelector('.assignrows').append(row);
        row.querySelector('input').focus();
      } else if (e.target.closest('.series-remove')) {
        closeChoices();
        const row = e.target.closest('.assignrow');
        const next = row.nextElementSibling?.querySelector('input') || row.previousElementSibling?.querySelector('input');
        row.remove();
        (next || series.querySelector('.series-add')).focus();
      }
    });
    series.addEventListener('keydown', function (e) {
      const field = e.target;
      const list = series.querySelector('#series-choices');
      if (e.isComposing) return;
      if (e.key === 'Escape') {
        if (!list || list.hidden) series.querySelector('.series-cancel')?.click();
        else closeChoices();
      } else if (!field.matches('[role=combobox]')) {
        return;
      } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault();
        if (list.hidden) showChoices(field, false);
        const options = [...list.querySelectorAll('[role="option"]:not([hidden])')];
        const i = options.indexOf(list.querySelector('[aria-selected="true"]'));
        const next = e.key === 'ArrowDown' ? options[i + 1] || options[0] : options[i - 1] || options.at(-1);
        highlight(field, next);
      } else if (e.key === 'Enter' && !list.hidden) {
        e.preventDefault();
        const option = list.querySelector('[aria-selected="true"]') || list.querySelector('#series-create');
        if (!option.hidden) chooseSeries(option);
      }
    });
  }

  const collectionAssign = document.getElementById('collection-assign');
  if (collectionAssign) {
    function focusCollection() {
      const field =
        collectionAssign.querySelector('input[type="checkbox"]') ||
        collectionAssign.querySelector('input[name="new"]');
      if (field) {
        field.focus({ preventScroll: true });
        collectionAssign.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
      } else {
        document.querySelector('.book-add-menu summary')?.focus({ preventScroll: true });
      }
    }

    collectionAssign.addEventListener('htmx:beforeSwap', function (e) {
      if (
        e.detail.target === collectionAssign &&
        (e.detail.xhr.status === 400 || e.detail.xhr.status === 409)
      ) {
        e.detail.shouldSwap = true;
        e.detail.isError = false;
      }
    });
    collectionAssign.addEventListener('htmx:afterSettle', function (e) {
      if (e.detail.target !== collectionAssign) return;
      if (collectionAssign.querySelector('form')) {
        document.getElementById('series-assign')?.replaceChildren();
      }
      focusCollection();
      const notice = document.querySelector('.collection-notice');
      if (notice) setTimeout(() => notice.remove(), 4000);
    });
    collectionAssign.addEventListener('click', function (e) {
      if (!e.target.closest('.collection-cancel')) return;
      e.preventDefault();
      if (collectionAssign.querySelector('form.htmx-request')) return;
      collectionAssign.replaceChildren();
      focusCollection();
    });
    collectionAssign.addEventListener('keydown', function (e) {
      if (e.isComposing || e.key !== 'Escape') return;
      collectionAssign.querySelector('.collection-cancel')?.click();
    });
  }

  // Book page: unified Audiobook tabs and inline panel toggles.
  (function () {
    function selectAudiobookTab(section, name, moveFocus) {
      if (!section || !name) return;
      section.open = true;
      const tabs = section.querySelectorAll('[data-audiobook-tab]');
      const panels = section.querySelectorAll('[data-audiobook-panel]');
      let activeTab = null;
      tabs.forEach(function (tab) {
        const match = tab.dataset.audiobookTab === name;
        tab.classList.toggle('is-active', match);
        tab.setAttribute('aria-selected', match ? 'true' : 'false');
        tab.setAttribute('tabindex', match ? '0' : '-1');
        if (match) activeTab = tab;
      });
      panels.forEach(function (panel) {
        panel.hidden = panel.dataset.audiobookPanel !== name;
      });
      if (moveFocus && activeTab) activeTab.focus();
    }

    function openAudioTarget() {
      const section = document.getElementById('audiobook');
      if (!section) return;
      if (location.hash === '#audiobook') section.open = true;
      if (location.hash === '#listen' || location.hash === '#spotify-card') {
        const panel = document.getElementById(location.hash.slice(1))?.closest('[data-audiobook-panel]');
        if (panel) selectAudiobookTab(section, panel.dataset.audiobookPanel, false);
      }
    }
    openAudioTarget();
    window.addEventListener('hashchange', openAudioTarget);

    document.addEventListener('click', function (e) {
      const tab = e.target.closest && e.target.closest('[data-audiobook-tab]');
      if (tab) {
        const section = tab.closest('.book-audiobook');
        selectAudiobookTab(section, tab.dataset.audiobookTab, false);
        return;
      }

      const jump = e.target.closest && e.target.closest('[data-audiobook-select]');
      if (jump) {
        const section = document.getElementById('audiobook');
        selectAudiobookTab(section, jump.dataset.audiobookSelect, false);
        return;
      }

      const toggle = e.target.closest && e.target.closest('[data-toggle-target]');
      if (toggle) {
        const panel = document.getElementById(toggle.dataset.toggleTarget);
        if (!panel) return;
        const willOpen = panel.hidden;
        panel.hidden = !willOpen;
        toggle.setAttribute('aria-expanded', willOpen ? 'true' : 'false');
        if (willOpen) {
          const input = panel.querySelector('input[type="search"], input[type="text"]');
          if (input) input.focus();
        }
      }
    });

    // Mirror the same recording and narration fragments the tabs receive.
    function updateAudioLinks() {
      document.querySelectorAll('[data-audio-label]').forEach(link => {
        const panel = document.getElementById('audiobook-panel-' + link.dataset.audiobookSelect);
        const recording = panel.querySelector('.audiobook-recording-info');
        link.hidden = !recording;
        if (!recording) return;
        const progress = panel.querySelector('.narrate-progress');
        const status = recording.querySelector('.abs-warning, .audiobook-linked-badge');
        let summary = status.textContent.trim();
        if (progress) {
          const percent = progress.querySelector('strong');
          summary = progress.querySelector('span').textContent;
          if (percent) summary += ' · ' + percent.textContent;
        } else if (panel.querySelector('.transcript-count')) {
          summary += ' · Transcript ready';
        }
        link.title = link.dataset.audioLabel + ' · ' + summary;
        link.setAttribute('aria-label', link.title);
      });
    }
    updateAudioLinks();
    document.addEventListener('htmx:afterSwap', function (e) {
      if (e.target.closest('#audiobook')) updateAudioLinks();
      if (!e.target.matches('.audiobook-provider-body')) return;
      const panel = e.target.closest('[data-audiobook-panel]');
      if (!panel) return;
      const tab = document.getElementById(panel.getAttribute('aria-labelledby'));
      tab.querySelector('.tab-indicator').hidden = !panel.querySelector('.audiobook-recording-head');
    });

    document.addEventListener('keydown', function (e) {
      const tab = e.target.closest && e.target.closest('[data-audiobook-tab]');
      if (!tab) return;
      const section = tab.closest('.book-audiobook');
      if (!section) return;
      const tabs = Array.prototype.slice.call(section.querySelectorAll('[data-audiobook-tab]'));
      const idx = tabs.indexOf(tab);
      if (idx === -1) return;
      let next = -1;
      if (e.key === 'ArrowRight') next = (idx + 1) % tabs.length;
      else if (e.key === 'ArrowLeft') next = (idx - 1 + tabs.length) % tabs.length;
      else if (e.key === 'Home') next = 0;
      else if (e.key === 'End') next = tabs.length - 1;
      if (next !== -1) {
        e.preventDefault();
        selectAudiobookTab(section, tabs[next].dataset.audiobookTab, true);
      }
    });
  })();

})();

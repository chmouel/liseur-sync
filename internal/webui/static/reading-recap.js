const recap = document.querySelector('.reading-recap');
const poster = recap.querySelector('.recap-poster');
const imageButton = recap.querySelector('[data-recap-png]');
const printButton = recap.querySelector('[data-recap-print]');
const status = recap.querySelector('[data-recap-status]');

async function loadBook(book) {
  const image = book.querySelector('img');
  try {
    await image.decode();
    return { book, image };
  } catch {
    book.closest('li').remove();
    return null;
  }
}

async function showBooks() {
  const candidates = Array.from(poster.querySelectorAll('.recap-book'));
  const books = (await Promise.all(candidates.map(loadBook))).filter(Boolean);
  poster.querySelector('[data-recap-count]').textContent = String(books.length);
  const first = books[0];
  if (!first) {
    poster.querySelector('.recap-empty').hidden = false;
    return books;
  }
  const feature = poster.querySelector('.recap-feature');
  feature.href = first.book.href;
  feature.querySelector('.recap-cover').append(first.image.cloneNode());
  feature.querySelector('strong').textContent = text(first.book, '.recap-book-title');
  feature.querySelector('.recap-feature-time').textContent =
    [text(first.book, '.recap-book-time'), text(first.book, '.recap-book-status')].filter(Boolean).join(' · ');
  feature.hidden = false;
  poster.querySelector('.recap-shelf').hidden = false;
  return books;
}

function text(node, selector) {
  return node.querySelector(selector)?.textContent.trim() || '';
}

function fit(ctx, value, width) {
  if (ctx.measureText(value).width <= width) return value;
  const chars = Array.from(value);
  let length = chars.length;
  // Narrow the prefix with a binary search. Titles can come from imported books.
  let start = 0;
  while (start < length) {
    const mid = Math.ceil((start + length) / 2);
    if (ctx.measureText(chars.slice(0, mid).join('') + '…').width <= width) start = mid;
    else length = mid - 1;
  }
  return chars.slice(0, start).join('').trimEnd() + '…';
}

function titleLines(ctx, title, width, maxLines) {
  const words = title.split(/\s+/);
  const lines = [];
  let line = '';
  for (const [i, word] of words.entries()) {
    const next = line ? line + ' ' + word : word;
    if (line && ctx.measureText(next).width > width) {
      lines.push(line);
      if (lines.length === maxLines - 1) {
        lines.push(fit(ctx, words.slice(i).join(' '), width));
        return lines;
      }
      line = fit(ctx, word, width);
    } else {
      line = fit(ctx, next, width);
    }
  }
  lines.push(line);
  return lines;
}

function drawPoster(books) {
  const theme = getComputedStyle(poster);
  const color = key => theme.getPropertyValue('--recap-' + key).trim();
  const serif = color('serif');
  const columns = Math.max(4, Math.ceil(Math.sqrt(books.length * 1.6)));
  const margin = 52, gap = 18, tile = 166, coverHeight = 249, rowHeight = 344;
  const shelfTop = poster.querySelector('.recap-bars') ? 330 : 270;
  const contentWidth = columns * (tile + gap) - gap;
  const width = contentWidth + 2 * margin;
  const bottom = shelfTop + Math.ceil(books.length / columns) * rowHeight;
  const height = bottom + 64;
  // Keep the entire shelf in one image within common mobile canvas limits.
  const scale = Math.min(1, 8192 / Math.max(width, height), Math.sqrt(15_000_000 / (width * height)));
  const canvas = document.createElement('canvas');
  canvas.width = Math.floor(width * scale);
  canvas.height = Math.floor(height * scale);
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('Canvas unavailable');
  ctx.scale(canvas.width / width, canvas.height / height);
  ctx.textBaseline = 'top';
  ctx.fillStyle = color('paper');
  ctx.fillRect(0, 0, width, height);

  function write(value, x, y, font, fill, maxWidth = contentWidth) {
    ctx.font = font;
    ctx.fillStyle = fill;
    ctx.fillText(value, x, y, maxWidth);
  }

  function rule(y, fill = color('rule')) {
    ctx.fillStyle = fill;
    ctx.fillRect(margin, y, contentWidth, 1);
  }

  rule(40, color('ink'));
  write(text(poster, '.recap-dates'), margin, 55, '600 19px sans-serif', color('accent'));
  write(text(poster, 'h1'), margin, 86, '64px ' + serif, color('ink'));
  rule(164, color('ink'));
  rule(168, color('ink'));
  const stats = Array.from(poster.querySelectorAll('.recap-totals > div'));
  const statWidth = contentWidth / stats.length;
  stats.forEach((stat, i) => {
    const x = margin + i * statWidth;
    write(text(stat, 'dd'), x, 184, '37px ' + serif, color('ink'), statWidth - gap);
    write(text(stat, 'dt'), x, 226, '17px sans-serif', color('muted'), statWidth - gap);
  });
  const bars = Array.from(poster.querySelectorAll('.recap-bar .daybar-track > span'));
  bars.forEach((bar, i) => {
    const step = contentWidth / bars.length;
    const ratio = bar.offsetHeight / bar.parentElement.offsetHeight;
    const barHeight = Math.max(2, 36 * ratio);
    ctx.fillStyle = getComputedStyle(bar).backgroundColor;
    ctx.fillRect(margin + i * step, 294 - barHeight, step - 3, barHeight);
  });
  if (bars.length) {
    const labels = Array.from(poster.querySelectorAll('.recap-bar-caption'));
    const step = contentWidth / labels.length;
    const every = Math.ceil(labels.length / 12);
    labels.forEach((label, i) => {
      if (i % every !== 0 && i !== labels.length - 1) return;
      ctx.textAlign = i === labels.length - 1 ? 'right' : 'left';
      write(label.textContent, i === labels.length - 1 ? width - margin : margin + i * step, 302,
        '13px sans-serif', color('muted'));
    });
    ctx.textAlign = 'left';
  }

  function drawBook(book, image, x, y) {
    ctx.fillStyle = color('mat');
    ctx.fillRect(x, y, tile, coverHeight);
    const zoom = Math.min(tile / image.naturalWidth, coverHeight / image.naturalHeight);
    const w = image.naturalWidth * zoom, h = image.naturalHeight * zoom;
    ctx.drawImage(image, x + (tile - w) / 2, y + (coverHeight - h) / 2, w, h);
    ctx.font = '600 18px ' + serif;
    const lines = titleLines(ctx, text(book, '.recap-book-title'), tile, 2);
    lines.forEach((line, i) => write(line, x, y + coverHeight + 8 + i * 20,
      '600 18px ' + serif, color('ink'), tile));
    const time = text(book, '.recap-book-time');
    let statusY = y + coverHeight + 10 + lines.length * 20;
    if (time) {
      write(time, x, statusY, '14px sans-serif', color('muted'), tile);
      statusY += 18;
    }
    const state = book.querySelector('.recap-book-status');
    write(state.textContent.trim(), x, statusY, '600 14px sans-serif', getComputedStyle(state).color, tile);
  }

  books.forEach(({ book, image }, i) => drawBook(book, image,
    margin + i % columns * (tile + gap), shelfTop + Math.floor(i / columns) * rowHeight));
  rule(bottom, color('ink'));
  rule(bottom + 4, color('ink'));
  ctx.textAlign = 'right';
  write(text(poster, '.recap-imprint'), width - margin, bottom + 18, '16px sans-serif', color('muted'));
  return new Promise((resolve, reject) => {
    canvas.toBlob(blob => blob ? resolve(blob) : reject(new Error('PNG encoding failed')), 'image/png');
  });
}

const books = imageButton ? await showBooks() : [];
if (books.length) {
  imageButton.hidden = false;
  imageButton.addEventListener('click', async () => {
    imageButton.disabled = true;
    status.hidden = false;
    status.textContent = 'Preparing your image…';
    try {
      const url = URL.createObjectURL(await drawPoster(books));
      const link = document.createElement('a');
      link.href = url;
      link.download = `liseur-recap-${poster.dataset.from}-${poster.dataset.to}.png`;
      document.body.append(link);
      link.click();
      link.remove();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
      status.textContent = 'Your PNG is ready.';
    } catch {
      status.textContent = 'Could not create the PNG. Try again or save a PDF.';
    } finally {
      imageButton.disabled = false;
    }
  });
  printButton.hidden = false;
  printButton.addEventListener('click', () => window.print());
}

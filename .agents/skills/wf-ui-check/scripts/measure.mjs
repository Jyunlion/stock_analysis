/* eslint-disable */
import { createRequire } from 'node:module';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { hoverShift, pressControls, tabThrough } from './probe.mjs';

const usage = `Usage: node measure.mjs --base <url> --out <dir> [options] <path>...

  --state <file>    Playwright storage state for signed-in pages
  --widths <list>   comma-separated widths (default 320,360,768,1280 plus both sides of each CSS breakpoint)
  --wait <selector> element that shows the page is ready
  --no-webkit       skip the Safari engine
  --no-press        do not click the controls (writes are always blocked: only GET requests go out)
  --max <n>         most controls to click, tab to and hover per page (default 40)

Run it from a directory where "playwright" and "axe-core" are installed.`;

const options = { paths: [], webkit: true, press: true, max: 40 };
const args = process.argv.slice(2);
while (args.length) {
  const arg = args.shift();
  if (arg === '--no-webkit') options.webkit = false;
  else if (arg === '--no-press') options.press = false;
  else if (arg === '--help') { console.log(usage); process.exit(0); }
  else if (arg.startsWith('--')) options[arg.slice(2)] = args.shift();
  else options.paths.push(arg);
}
if (!options.base || !options.out || !options.paths.length) { console.error(usage); process.exit(2); }

const require = createRequire(join(process.cwd(), 'package.json'));
const load = (names) => {
  for (const name of names) {
    try { return require(name); } catch (error) { if (error.code !== 'MODULE_NOT_FOUND') throw error; }
  }
  return null;
};
const playwright = load(['playwright', '@playwright/test', 'playwright-core']);
if (!playwright) { console.error(`Playwright not found from ${process.cwd()}.\n\n${usage}`); process.exit(2); }
let axeSource = null;
try { axeSource = readFileSync(require.resolve('axe-core/axe.min.js'), 'utf8'); } catch { axeSource = null; }

const out = resolve(options.out);
mkdirSync(out, { recursive: true });

const observeShift = () => {
  window.__shifts = [];
  if (!PerformanceObserver.supportedEntryTypes?.includes('layout-shift')) return;
  new PerformanceObserver((list) => {
    for (const entry of list.getEntries()) {
      if (entry.hadRecentInput) continue;
      const nodes = entry.sources.map(({ node }) => (node?.nodeType === 1 ? node : node?.parentElement)).filter(Boolean);
      window.__shifts.push({ value: entry.value, time: entry.startTime, elements: nodes.map((n) => n.tagName.toLowerCase() + (n.id ? `#${n.id}` : '') + [...n.classList].slice(0, 2).map((c) => `.${c}`).join('')) });
    }
  }).observe({ type: 'layout-shift', buffered: true });
};

const readBreakpoints = () => {
  const found = new Set();
  const toPx = (value, unit) => Math.round(unit === 'px' ? value : value * 16);
  const visit = (rules) => {
    for (const rule of rules) {
      if (rule.media) {
        const text = rule.media.mediaText;
        for (const [, kind, value, unit] of text.matchAll(/(min|max)-width:\s*([\d.]+)(px|r?em)/g)) found.add(toPx(+value, unit) + (kind === 'max' ? 1 : 0));
        for (const [, operator, value, unit] of text.matchAll(/width\s*([<>]=?)\s*([\d.]+)(px|r?em)/g)) found.add(toPx(+value, unit) + (operator === '<=' || operator === '>' ? 1 : 0));
      }
      if (rule.cssRules) visit(rule.cssRules);
    }
  };
  for (const sheet of document.styleSheets) { try { visit(sheet.cssRules); } catch { continue; } }
  return [...found].filter((width) => width > 320 && width <= 1920).sort((a, b) => a - b);
};

const inspect = (touch) => {
  const findings = [];
  const viewport = document.documentElement.clientWidth;
  const styles = new Map();
  const css = (el) => styles.get(el) ?? styles.set(el, getComputedStyle(el)).get(el);
  const name = (el) => {
    const base = el.tagName.toLowerCase() + (el.id ? `#${el.id}` : '') + [...el.classList].slice(0, 3).map((c) => `.${c}`).join('');
    const text = (el.innerText || el.getAttribute('aria-label') || el.getAttribute('placeholder') || el.getAttribute('alt') || el.getAttribute('src')?.split('/').pop() || '').trim().replace(/\s+/g, ' ').slice(0, 30);
    return text ? `${base} "${text}"` : base;
  };
  const add = (type, el, detail) => {
    const { x, y, width, height } = el.getBoundingClientRect();
    findings.push({ type, element: name(el), detail, box: [x + scrollX, y + scrollY, width, height].map(Math.round) });
  };
  const visible = (el) => {
    const box = el.getBoundingClientRect();
    return box.width > 1 && box.height > 1 && (el.checkVisibility?.({ checkOpacity: true, checkVisibilityCSS: true }) ?? css(el).visibility === 'visible');
  };
  const ancestors = function* (el) { for (let p = el.parentElement; p; p = p.parentElement) yield p; };
  const floats = (el) => [el, ...ancestors(el)].some((p) => ['fixed', 'sticky'].includes(css(p).position));
  const ownText = (el) => [...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
  const clips = (value) => ['hidden', 'clip', 'auto', 'scroll'].includes(value);
  const all = [...document.body.querySelectorAll('*')].filter((el) => !el.closest('svg *') && visible(el));

  if (document.documentElement.scrollWidth > viewport + 1) {
    const wide = all.filter((el) => el.getBoundingClientRect().right + scrollX > viewport + 1 && ![...ancestors(el)].some((p) => p !== document.body && clips(css(p).overflowX)));
    const outermost = wide.filter((el) => !wide.includes(el.parentElement));
    for (const el of outermost.slice(0, 10)) add('overflow', el, `page scrolls sideways; ends ${Math.round(el.getBoundingClientRect().right + scrollX - viewport)}px past the ${viewport}px screen`);
    if (!wide.length) add('overflow', document.body, `page is ${document.documentElement.scrollWidth}px wide on a ${viewport}px screen`);
  }

  for (const el of all) {
    const style = css(el);
    const spillX = el.scrollWidth - el.clientWidth;
    const spillY = el.scrollHeight - el.clientHeight;
    const hides = (value) => value === 'hidden' || value === 'clip';
    if (ownText(el) && hides(style.overflowX) && spillX > 1) add('truncation', el, `${spillX}px of text is cut off sideways; full text: "${el.textContent.trim().slice(0, 80)}"`);
    else if (ownText(el) && hides(style.overflowY) && spillY > 4) add('truncation', el, `${spillY}px of text is cut off below`);
    else if (ownText(el) && style.overflowX === 'visible' && style.display !== 'inline' && spillX > 2) add('overflow', el, `text sticks ${spillX}px out of its box`);
  }

  const interactive = all.filter((el) => el.matches('a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [role=link], [role=tab], [role=checkbox], [role=switch], [role=menuitem]') && !el.disabled);
  for (const el of interactive) {
    const label = el.closest('label') ?? (el.id && document.querySelector(`label[for="${CSS.escape(el.id)}"]`));
    if (el.matches('a') && css(el).display === 'inline' && ownText(el.parentElement)) continue;
    const boxes = [el, label].filter(Boolean).map((target) => target.getBoundingClientRect());
    const width = Math.max(...boxes.map((b) => b.width));
    const height = Math.max(...boxes.map((b) => b.height));
    const minimum = touch ? 44 : 24;
    if (Math.min(width, height) < minimum - 0.5) add('touch-target', el, `${Math.round(width)}x${Math.round(height)}px, needs ${minimum}x${minimum}${Math.min(width, height) < 23.5 ? ' (also below the 24px WCAG AA minimum)' : ''}`);
  }

  const solid = all.filter((el) => (ownText(el) || interactive.includes(el) || el.matches('img, video, canvas')) && !floats(el));
  const boxes = solid.map((el) => ({ el, box: el.getBoundingClientRect() })).sort((a, b) => a.box.top - b.box.top);
  for (let i = 0; i < boxes.length; i++) {
    for (let j = i + 1; j < boxes.length && boxes[j].box.top < boxes[i].box.bottom; j++) {
      const [a, b] = [boxes[i], boxes[j]];
      if (a.el.contains(b.el) || b.el.contains(a.el) || a.el.control === b.el || b.el.control === a.el) continue;
      const w = Math.min(a.box.right, b.box.right) - Math.max(a.box.left, b.box.left);
      const h = Math.min(a.box.bottom, b.box.bottom) - Math.max(a.box.top, b.box.top);
      if (w > 3 && h > 3 && (w * h) / Math.min(a.box.width * a.box.height, b.box.width * b.box.height) > 0.15) add('overlap', b.el, `covers or is covered by ${name(a.el)} (${Math.round(w)}x${Math.round(h)}px)`);
    }
  }

  for (const parent of all) {
    const children = [...parent.children].filter((el) => visible(el) && !['absolute', 'fixed'].includes(css(el).position) && css(el).display !== 'inline');
    if (children.length < 2) continue;
    const rects = children.map((el) => el.getBoundingClientRect());
    const column = rects.every((r, i) => !i || r.top >= rects[i - 1].bottom - 1);
    const row = rects.every((r, i) => !i || r.left >= rects[i - 1].right - 1);
    if (!column && !row) continue;
    const edges = column ? [(r) => r.left] : [(r) => r.top, (r) => r.top + r.height / 2, (r) => r.bottom];
    const offsets = edges.map((edge) => rects.map((r) => Math.abs(edge(r) - edge(rects[0]))));
    if (!offsets.some((list) => list.every((d) => d < 1))) {
      const worst = offsets.map((list) => Math.max(...list)).sort((a, b) => a - b)[0];
      if (worst <= 6) add('alignment', parent, `children are ${worst.toFixed(1)}px off a shared ${column ? 'left edge' : 'line'}`);
    }
    if (children.length < 4) continue;
    const gaps = rects.slice(1).map((r, i) => Math.round(column ? r.top - rects[i].bottom : r.left - rects[i].right));
    const counts = Map.groupBy ? [...Map.groupBy(gaps, (g) => g)].map(([g, l]) => [g, l.length]) : Object.entries(gaps.reduce((m, g) => ({ ...m, [g]: (m[g] ?? 0) + 1 }), {})).map(([g, n]) => [+g, n]);
    const [usual, times] = counts.sort((a, b) => b[1] - a[1])[0];
    if (times > gaps.length / 2 && gaps.some((g) => Math.abs(g - usual) > 1)) add('spacing', parent, `gaps between children are ${gaps.join(', ')}px; most are ${usual}px`);
  }

  for (const el of all) {
    if (css(el).cursor !== 'pointer' || css(el.parentElement).cursor === 'pointer' || el.closest('a[href], button, input, select, textarea, summary, label, [tabindex]') || el.querySelector('a[href], button, input, select, textarea, summary, [tabindex]')) continue;
    add('keyboard', el, 'can be clicked but not reached with the keyboard');
  }

  for (const el of all.filter((node) => node.matches('img'))) {
    const { width, height } = el.getBoundingClientRect();
    if (el.complete && !el.naturalWidth && el.currentSrc) add('image', el, 'image did not load');
    else if (el.naturalWidth && css(el).objectFit === 'fill' && Math.abs(width / height / (el.naturalWidth / el.naturalHeight) - 1) > 0.05) add('image', el, `stretched: shown ${Math.round(width)}x${Math.round(height)}, original ${el.naturalWidth}x${el.naturalHeight}`);
  }

  const textual = all.filter((el) => ownText(el) && el.innerText?.trim());
  for (const el of textual) if (parseFloat(css(el).fontSize) < 12) add('small-text', el, `${css(el).fontSize} text`);

  const sizes = textual.filter((el) => el.matches('p, li, td, dd')).map((el) => parseFloat(css(el).fontSize)).sort((a, b) => a - b);
  const body = sizes[Math.floor(sizes.length / 2)];
  for (const el of all.filter((node) => node.matches('h1, h2') && node.innerText.trim())) {
    if (body && parseFloat(css(el).fontSize) <= body && +css(el).fontWeight < 600) add('heading', el, `same size and weight as body text (${css(el).fontSize})`);
  }

  const segmenter = new Intl.Segmenter('zh-Hant', { granularity: 'word' });
  const short = 'h1, h2, h3, h4, button, [role=button], [role=tab], label, th, nav a, [class*=btn], [class*=tag], [class*=badge]';
  for (const el of all.filter((node) => node.matches(short) && !node.querySelector(short) && /\p{Script=Han}/u.test(node.innerText ?? ''))) {
    const chars = [];
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      if (!visible(node.parentElement)) continue;
      for (let i = 0; i < node.length; i++) {
        const range = document.createRange();
        range.setStart(node, i);
        range.setEnd(node, i + 1);
        const box = range.getClientRects()[0];
        if (box?.width) chars.push({ char: node.data[i], middle: box.top + box.height / 2, height: box.height });
      }
    }
    let line = 0;
    chars.forEach((c, i) => { if (i && c.middle - chars[i - 1].middle > c.height / 2) line += 1; c.line = line; });
    if (!line) continue;
    const text = chars.map((c) => c.char).join('');
    const last = chars.filter((c) => c.line === line).map((c) => c.char).join('').trim();
    const split = [...segmenter.segment(text)].filter(({ segment, index, isWordLike }) => isWordLike && /^\p{Script=Han}{2,}$/u.test(segment) && chars[index].line !== chars[index + segment.length - 1].line).map(({ segment }) => segment);
    if ([...last].length <= 2) add('line-break', el, `last line is only 「${last}」`);
    else if (split.length) add('line-break', el, `splits the word 「${split.join('」「')}」 across lines`);
    else if (!el.matches('h1, h2, h3, h4')) add('line-break', el, `wraps to ${line + 1} lines`);
  }

  const texts = [...new Set(textual.filter((el) => !interactive.some((control) => control.contains(el)) && !el.matches('h1, h2, h3, td, th, label')).map((el) => el.innerText.trim().replace(/\s+/g, ' ')).filter((text) => [...text].length >= 8))].slice(0, 80);

  const buttons = interactive.filter((el) => el.matches('button, [role=button], input[type=submit], a[class*=btn], a[class*=button]')).map((el) => {
    const s = css(el);
    return { element: name(el), look: `bg ${s.backgroundColor} | text ${s.color} | radius ${s.borderRadius} | font ${s.fontSize}/${s.fontWeight} | height ${Math.round(el.getBoundingClientRect().height)}` };
  });
  return { findings, buttons, texts };
};

const audit = async () => {
  const { violations, incomplete } = await window.axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'], rules: { 'target-size': { enabled: false } } });
  const describe = (node) => {
    const el = document.querySelector(node.target.flat()[0]);
    const box = el?.getBoundingClientRect();
    return { element: `${node.target.flat().join(' ')} "${(el?.innerText ?? '').trim().replace(/\s+/g, ' ').slice(0, 30)}"`, box: box ? [box.x + scrollX, box.y + scrollY, box.width, box.height].map(Math.round) : null };
  };
  const findings = violations.flatMap(({ id, help, nodes }) => nodes.map((node) => {
    if (id !== 'color-contrast') return { type: 'accessibility', ...describe(node), detail: `${help} (${id})` };
    const { contrastRatio, expectedContrastRatio, fgColor, bgColor } = node.any[0].data;
    return { type: 'contrast', ...describe(node), detail: `${contrastRatio}:1 (${fgColor} on ${bgColor}), needs ${expectedContrastRatio}` };
  }));
  const unsure = incomplete.filter(({ id }) => id === 'color-contrast').flatMap(({ nodes }) => nodes.map((node) => ({ selector: node.target.flat()[0], ...describe(node) }))).slice(0, 20);
  return { findings, unsure };
};

const pictureContrast = async (page, unsure) => {
  const findings = [];
  const reader = await page.context().newPage();
  for (const { selector, element, box } of unsure) {
    const target = page.locator(selector).first();
    const style = await target.evaluate((el) => { const s = getComputedStyle(el); return { color: s.color, large: parseFloat(s.fontSize) >= 24 || (parseFloat(s.fontSize) >= 18.66 && +s.fontWeight >= 700) }; }).catch(() => null);
    if (!style) continue;
    await target.evaluate((el) => { el.dataset.was = el.getAttribute('style') ?? ''; el.style.setProperty('transition', 'none', 'important'); el.style.setProperty('color', 'transparent', 'important'); el.style.setProperty('text-shadow', 'none', 'important'); });
    const shot = await target.screenshot({ timeout: 2000 }).catch(() => null);
    await target.evaluate((el) => { el.setAttribute('style', el.dataset.was); delete el.dataset.was; });
    if (!shot) continue;
    const worst = await reader.evaluate(async ([data, color]) => {
      const image = await createImageBitmap(new Blob([Uint8Array.from(atob(data), (c) => c.charCodeAt(0))]));
      const canvas = new OffscreenCanvas(image.width, image.height);
      const pen = canvas.getContext('2d', { willReadFrequently: true });
      const light = ([r, g, b]) => [r, g, b].map((v) => v / 255).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)).reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0);
      pen.fillStyle = color;
      pen.fillRect(0, 0, 1, 1);
      const text = light(pen.getImageData(0, 0, 1, 1).data);
      pen.drawImage(image, 0, 0);
      const { data: pixels } = pen.getImageData(0, 0, image.width, image.height);
      const ratios = [];
      const step = Math.max(1, Math.floor(pixels.length / 4 / 5000)) * 4;
      for (let i = 0; i < pixels.length; i += step) { const back = light(pixels.subarray(i, i + 3)); ratios.push((Math.max(text, back) + 0.05) / (Math.min(text, back) + 0.05)); }
      return ratios.sort((a, b) => a - b)[Math.floor(ratios.length * 0.1)];
    }, [shot.toString('base64'), style.color]);
    const needed = style.large ? 3 : 4.5;
    if (worst < needed) findings.push({ type: 'contrast', element, box, detail: `about ${worst.toFixed(1)}:1 at the hardest places of the picture or gradient behind it, needs ${needed}` });
  }
  await reader.close();
  return findings;
};

const slug = (path) => path.replace(/^\/|\/$/g, '').replace(/[^\w-]+/g, '-') || 'home';
const url = (path) => new URL(path, options.base).href;
const results = [];
const skipped = [];

const visit = async (browser, engine, path, width, breakpoint) => {
  const touch = width < 1024;
  const context = await browser.newContext({ viewport: { width, height: touch ? 800 : 900 }, hasTouch: touch, storageState: options.state, reducedMotion: 'reduce' });
  try {
    const page = await context.newPage();
    const errors = [];
    page.on('pageerror', (error) => errors.push(error.message));
    await page.addInitScript(observeShift);
    const file = `${slug(path)}-${width}-${engine}`;
    const response = await page.goto(url(path), { waitUntil: 'commit' });
    const early = !breakpoint && engine === 'chromium';
    if (early) await page.waitForFunction(() => document.body?.innerText.trim(), null, { timeout: 5000 }).then(() => page.screenshot({ path: join(out, `${file}-early.png`) })).catch(() => {});
    await page.waitForLoadState('load');
    await page.waitForLoadState('networkidle', { timeout: 5000 }).catch(() => {});
    if (options.wait) await page.locator(options.wait).first().waitFor({ timeout: 10000 });
    await page.evaluate(() => document.fonts.ready.then(() => new Promise((done) => setTimeout(done, 300))));
    const breakpoints = await page.evaluate(readBreakpoints);
    const shifts = await page.evaluate(() => window.__shifts);
    const { findings, buttons, texts } = await page.evaluate(inspect, touch);
    if (axeSource && engine === 'chromium' && !breakpoint) {
      await page.evaluate(axeSource);
      const { findings: broken, unsure } = await page.evaluate(audit);
      findings.push(...broken, ...await pictureContrast(page, unsure));
    }
    const cls = shifts.reduce((sum, shift) => sum + shift.value, 0);
    if (cls > 0.1) findings.push({ type: 'layout-shift', element: [...new Set(shifts.flatMap((s) => s.elements))].slice(0, 5).join(', '), detail: `CLS ${cls.toFixed(2)}, good is 0.1 or less`, box: null });
    await page.screenshot({ path: join(out, `${file}.png`), fullPage: true });
    results.push({ path, width, engine, status: response?.status(), finalUrl: page.url(), screenshot: `${file}.png`, errors, findings, buttons, texts });
    return breakpoints;
  } catch (error) {
    skipped.push(`${path} at ${width} in ${engine}: ${error.message.split('\n')[0]}`);
    return [];
  } finally {
    await context.close();
  }
};

const inBatches = async (jobs, size = 4) => {
  const values = [];
  const queue = [...jobs.entries()];
  await Promise.all(Array.from({ length: size }, async () => {
    for (let next = queue.shift(); next; next = queue.shift()) values[next[0]] = await next[1]();
  }));
  return values;
};

const chromium = await playwright.chromium.launch();
const base = options.widths ? options.widths.split(',').map(Number) : [320, 360, 768, 1280];
const phone = base.find((width) => width >= 360) ?? base[0];
const found = await inBatches(options.paths.flatMap((path) => base.map((width) => () => visit(chromium, 'chromium', path, width, false))));
const breakpoints = [...new Set(found.flat())].sort((a, b) => a - b);
if (!options.widths) {
  const edges = [...new Set(breakpoints.flatMap((width) => [width - 1, width]))].filter((width) => !base.includes(width));
  await inBatches(options.paths.flatMap((path) => edges.map((width) => () => visit(chromium, 'chromium', path, width, true))));
}

const presses = [];
await inBatches(options.paths.flatMap((path) => {
  const width = base.at(-1);
  const settings = { browser: chromium, contextOptions: { viewport: { width, height: 900 }, storageState: options.state, reducedMotion: 'reduce' }, url: url(path), wait: options.wait, limit: +options.max, inBatches };
  const record = (findings) => results.push({ path, width, engine: 'chromium', extra: true, errors: [], findings, buttons: [], texts: [] });
  const job = (label, run) => () => run().catch((error) => skipped.push(`${label} on ${path}: ${error.message.split('\n')[0]}`));
  return [
    job('keyboard focus', async () => record(await tabThrough(settings))),
    job('hover', async () => record(await hoverShift(settings))),
    ...(options.press ? [job('pressing controls', async () => { const { findings, pressed, total } = await pressControls(settings); record(findings); presses.push(`${path} ${pressed}/${total}`); })] : []),
  ];
}), 3);
if (!options.press) skipped.push('controls that do nothing: --no-press was used');
await chromium.close();

if (options.webkit) {
  const webkit = await playwright.webkit?.launch().catch(() => null);
  if (webkit) {
    await inBatches(options.paths.flatMap((path) => [phone, base.at(-1)].map((width) => () => visit(webkit, 'webkit', path, width, false))));
    await webkit.close();
  } else skipped.push('Safari engine (WebKit) is not installed: npx playwright install webkit');
}
if (!axeSource) skipped.push('contrast and accessibility: axe-core is not installed');

const merged = new Map();
for (const { path, width, engine, findings } of results) {
  for (const { type, element, detail, box } of findings) {
    const key = [path, type, type === 'layout-shift' ? '' : element].join('|');
    const entry = merged.get(key) ?? merged.set(key, { path, type, element, detail, box, seen: [] }).get(key);
    entry.seen.push(engine === 'chromium' ? `${width}` : `${width} ${engine}`);
  }
}
const looks = {};
for (const { path, width, engine, buttons } of results) {
  if (engine !== 'chromium' || width !== base.at(-1)) continue;
  for (const { element, look } of buttons) (looks[look] ??= []).push(`${path} ${element}`);
}
const texts = Object.fromEntries(options.paths.map((path) => [path, results.find((r) => r.path === path && r.width === base.at(-1) && !r.extra)?.texts ?? []]));
const views = results.filter((r) => !r.extra);
const report = { base: options.base, breakpoints, skipped, findings: [...merged.values()].sort((a, b) => a.path.localeCompare(b.path) || a.type.localeCompare(b.type)), buttonLooks: Object.entries(looks).map(([look, used]) => ({ look, count: used.length, examples: used.slice(0, 4) })).sort((a, b) => b.count - a.count), texts, pages: views.map(({ findings, buttons, texts: _, ...page }) => page) };
writeFileSync(join(out, 'report.json'), JSON.stringify(report, null, 2));

for (const { path, type, element, detail, seen } of report.findings) console.log(`${path}  [${type}]  ${element}  ${detail}  @ ${seen.join(', ')}`);
console.log(`\n${report.findings.length} candidates, ${views.length} page views, breakpoints: ${breakpoints.join(', ') || 'none found'}`);
if (presses.length) console.log(`controls pressed (visible at first load, writes blocked): ${presses.join(', ')}`);
console.log(`${report.buttonLooks.length} different button looks (see buttonLooks in report.json)`);
for (const { path, width, status, finalUrl, errors } of report.pages) {
  if (status >= 400) console.log(`HTTP ${status}: ${path} at ${width}`);
  if (new URL(finalUrl).pathname !== new URL(url(path)).pathname) console.log(`redirected: ${path} -> ${new URL(finalUrl).pathname}`);
  for (const error of errors) console.log(`page error on ${path} at ${width}: ${error}`);
}
for (const line of skipped) console.log(`not checked: ${line}`);
console.log(`report and screenshots: ${out}`);

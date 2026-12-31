/* eslint-disable */
const prepare = () => {
  const controls = 'a[href], button, summary, [role=button], [role=link], [role=tab], [role=switch], [role=menuitem], [role=checkbox], input[type=submit], input[type=button], input[type=checkbox], input[type=radio]';
  const pointer = (el) => getComputedStyle(el).cursor === 'pointer';
  const visible = (el) => el.getBoundingClientRect().width > 1 && el.getBoundingClientRect().height > 1 && el.checkVisibility({ checkOpacity: true, checkVisibilityCSS: true });
  const leaves = (el) => {
    if (!el.matches('a[href]')) return false;
    const target = new URL(el.href, location.href);
    if (target.origin !== location.origin || el.hasAttribute('download')) return true;
    return target.pathname === location.pathname && target.search === location.search && !target.hash && el.getAttribute('href') !== '#' && el.getAttribute('href') !== '';
  };
  window.__name = (el) => {
    const text = (el.innerText || el.getAttribute('aria-label') || el.title || el.value || '').trim().replace(/\s+/g, ' ').slice(0, 30);
    return el.tagName.toLowerCase() + (el.id ? `#${el.id}` : '') + [...el.classList].slice(0, 2).map((c) => `.${c}`).join('') + (text ? ` "${text}"` : '');
  };
  window.__box = (el) => { const r = el.getBoundingClientRect(); return [r.x + scrollX, r.y + scrollY, r.width, r.height].map(Math.round); };
  window.__controls = () => [...document.body.querySelectorAll('*')].filter((el) => {
    if (!visible(el) || el.disabled || el.closest('[aria-disabled=true], [aria-current], [aria-selected=true], [inert]') || leaves(el)) return false;
    if (el.matches(controls)) return !el.parentElement.closest(controls);
    if (!pointer(el) || el.closest(`${controls}, label`) || el.querySelector(controls)) return false;
    return !pointer(el.parentElement);
  });
};

const watch = (index) => {
  const el = window.__controls()[index];
  const signs = (window.__signs = { mutated: false, invalid: false, scrolled: false });
  new MutationObserver(() => { signs.mutated = true; }).observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
  addEventListener('invalid', () => { signs.invalid = true; }, true);
  addEventListener('scroll', () => { signs.scrolled = true; }, true);
  signs.state = el.querySelector?.('input')?.checked ?? el.checked;
  signs.focus = document.activeElement;
  signs.el = el;
};

const reacted = () => {
  const signs = window.__signs;
  if (!signs) return true;
  const { el } = signs;
  const active = document.activeElement;
  return signs.mutated || signs.invalid || signs.scrolled || (el.querySelector?.('input')?.checked ?? el.checked) !== signs.state || (active !== signs.focus && active !== el && active !== document.body && !el.contains(active));
};

const open = async (context, url, wait) => {
  const page = await context.newPage();
  await page.addInitScript(prepare);
  await page.goto(url, { waitUntil: 'load' });
  await page.waitForLoadState('networkidle', { timeout: 2000 }).catch(() => {});
  if (wait) await page.locator(wait).first().waitFor({ timeout: 10000 });
  await page.waitForTimeout(150);
  return page;
};

const press = async (context, url, wait, index) => {
  const page = await open(context, url, wait);
  try {
    const target = (await page.evaluateHandle((i) => window.__controls()[i], index)).asElement();
    if (!target) return null;
    const info = await target.evaluate((el) => ({ element: window.__name(el), box: window.__box(el) }));
    let responded = false;
    const answer = () => { responded = true; };
    await target.scrollIntoViewIfNeeded({ timeout: 1000 });
    await page.evaluate(watch, index);
    const before = page.url().split('#')[0];
    page.on('request', answer);
    page.on('popup', answer);
    page.on('download', answer);
    page.on('filechooser', answer);
    page.on('dialog', (dialog) => { answer(); dialog.dismiss().catch(() => {}); });
    const clicked = await target.click({ timeout: 2000 }).then(() => true, () => false);
    if (!clicked) return { type: 'dead-control', ...info, detail: 'cannot be clicked: something covers it or it keeps moving' };
    await page.waitForTimeout(700);
    if (responded || page.url().split('#')[0] !== before) return null;
    if (await page.evaluate(reacted).catch(() => true)) return null;
    return { type: 'dead-control', ...info, detail: 'clicked, and nothing on the page changed and no request was sent' };
  } finally {
    await page.close();
  }
};

export const pressControls = async ({ browser, contextOptions, url, wait, limit, inBatches }) => {
  const context = await browser.newContext({ ...contextOptions, serviceWorkers: 'block' });
  await context.route('**/*', (route) => (['GET', 'HEAD', 'OPTIONS'].includes(route.request().method()) ? route.continue() : route.abort()));
  try {
    const page = await open(context, url, wait);
    const names = await page.evaluate(() => window.__controls().map((el) => window.__name(el)));
    await page.close();
    const risky = /登出|退出|logout|log out|sign ?out/i;
    const indexes = names.map((name, i) => [name, i]).filter(([name]) => !risky.test(name)).map(([, i]) => i);
    const results = await inBatches(indexes.slice(0, limit).map((i) => () => press(context, url, wait, i).catch(() => null)), 6);
    return { findings: results.filter(Boolean), pressed: Math.min(indexes.length, limit), total: names.length };
  } finally {
    await context.close();
  }
};

const look = (el) => {
  const chain = [el, el.parentElement, el.parentElement?.parentElement].filter(Boolean);
  const read = (s) => [s.outlineStyle === 'none' ? '' : s.outlineStyle + s.outlineWidth + s.outlineColor, s.boxShadow, s.borderColor, s.borderWidth, s.backgroundColor, s.color, s.textDecorationLine, s.transform, s.opacity].join('|');
  return chain.flatMap((node) => [read(getComputedStyle(node)), read(getComputedStyle(node, '::before')), read(getComputedStyle(node, '::after'))]).join('||');
};

export const tabThrough = async ({ browser, contextOptions, url, wait, limit }) => {
  const context = await browser.newContext(contextOptions);
  try {
    const page = await open(context, url, wait);
    await page.addStyleTag({ content: '*,*::before,*::after{transition:none!important;animation:none!important}' }).catch(() => {});
    await page.evaluate((source) => { window.__look = (0, eval)(`(${source})`); window.__seen = new Set(); }, look.toString()).catch(() => {});
    const findings = [];
    for (let i = 0; i < limit; i++) {
      await page.keyboard.press('Tab');
      const step = await page.evaluate(() => {
        const el = document.activeElement;
        if (!el || el === document.body || window.__seen.has(el)) return null;
        window.__seen.add(el);
        const focused = window.__look(el);
        const r = el.getBoundingClientRect();
        const inside = r.bottom > 0 && r.right > 0 && r.top < innerHeight && r.left < innerWidth;
        const points = [[0.5, 0.5], [0.1, 0.2], [0.9, 0.8]].map(([x, y]) => document.elementFromPoint(r.left + r.width * x, r.top + r.height * y));
        const covered = inside && r.width > 1 && points.every((p) => p && !el.contains(p) && !p.contains(el) && !p.closest('label')?.contains(el));
        el.blur();
        const hidden = window.__look(el) === focused;
        el.focus({ preventScroll: true });
        return { element: window.__name(el), box: window.__box(el), hidden, covered, offscreen: !inside };
      });
      if (!step) break;
      const { element, box } = step;
      if (step.hidden) findings.push({ type: 'focus', element, box, detail: 'looks the same with and without keyboard focus' });
      if (step.covered) findings.push({ type: 'focus', element, box, detail: 'focused by Tab while completely covered by another element' });
    }
    return findings;
  } finally {
    await context.close();
  }
};

export const hoverShift = async ({ browser, contextOptions, url, wait, limit }) => {
  const context = await browser.newContext(contextOptions);
  try {
    const page = await open(context, url, wait);
    const count = Math.min(await page.evaluate(() => (window.__hover = window.__controls()).length), limit);
    const findings = [];
    for (let i = 0; i < count; i++) {
      await page.mouse.move(0, 0);
      const point = await page.evaluate((index) => {
        const el = window.__hover[index];
        el.scrollIntoView({ block: 'center', behavior: 'instant' });
        const around = [...(el.parentElement?.children ?? []), ...(el.parentElement?.parentElement?.children ?? [])].filter((n) => !n.contains(el));
        window.__before = around.map((n) => [n, n.offsetLeft, n.offsetTop]);
        const r = el.getBoundingClientRect();
        return [r.x + r.width / 2, r.y + r.height / 2];
      }, i);
      await page.mouse.move(...point);
      await page.waitForTimeout(120);
      const moved = await page.evaluate((index) => {
        const far = Math.max(0, ...window.__before.map(([n, x, y]) => Math.max(Math.abs(n.offsetLeft - x), Math.abs(n.offsetTop - y))));
        return far > 1 ? { type: 'hover-shift', element: window.__name(window.__hover[index]), box: window.__box(window.__hover[index]), detail: `pointing at it moves its neighbors by ${far}px` } : null;
      }, i);
      if (moved) findings.push(moved);
    }
    return findings;
  } finally {
    await context.close();
  }
};

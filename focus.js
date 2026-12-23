const { chromium } = require('playwright');
(async () => {
  const b = await chromium.launch(); const p = await b.newPage(); const errors = [];
  p.on('pageerror', (e) => errors.push(e.message));
  await p.goto('http://localhost:8765/platte/test1');
  await p.locator('#entries a', { hasText: 'Projekte' }).focus();
  await p.keyboard.press('Enter');
  await p.waitForFunction(() => document.querySelectorAll('#crumbs li').length === 2);
  console.log(await p.title(), '|', await p.evaluate(() => document.activeElement.textContent), errors);
  await b.close();
})();

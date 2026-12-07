const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const base = process.env.ALS_BASE_URL || 'http://127.0.0.1:18181';
const artifacts = process.env.ALS_UAT_ARTIFACTS || 'output/uat';
const failures = [];
const check = (cond, msg) => { if (!cond) failures.push(msg); };
fs.mkdirSync(artifacts, { recursive: true });

(async () => {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext({ viewport: { width: 1440, height: 1000 } });
  const page = await context.newPage();
  page.setDefaultTimeout(30000);
  const consoleErrors = [];
  page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text()); });
  page.on('pageerror', (e) => consoleErrors.push('pageerror: ' + e.message));

  try {
    const resp = await page.goto(base + '/', { waitUntil: 'domcontentloaded' });
    check(resp && resp.status() === 200, 'root status ' + (resp && resp.status()));
    check((await page.title()) === 'ALS Axon Lab', 'title');
    check((await page.getByRole('heading', { name: 'ALS Axon Lab' }).count()) === 1, 'h1 missing');
    await page.waitForFunction(() => document.getElementById('conn')?.textContent === 'Live', null, { timeout: 15000 }).catch(() => {});
    check((await page.locator('#conn').textContent()) === 'Live', 'connection not Live');
    check((await page.locator('#axon, #kymo, #chart-atp, #chart-int, #chart-jam').count()) === 5, 'canvases missing');
    const atp = (await page.locator('#stat-atp').textContent()) || '';
    check(/\d/.test(atp), 'distal ATP stat empty');
    const clock0 = (await page.locator('#clock').textContent()) || '';
    check(/step\s+\d+/.test(clock0), 'clock missing step');
    await page.screenshot({ path: path.join(artifacts, 'live.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Config and sweep' }).click();
    await page.waitForSelector('#preset-select option', { state: 'attached' });
    const presetCount = await page.locator('#preset-select option').count();
    check(presetCount >= 7, 'preset options ' + presetCount);
    await page.selectOption('#preset-select', 'stmn2-loss-snph-release');
    const desc = (await page.locator('#preset-desc').textContent()) || '';
    check(desc.length > 10, 'preset description empty');
    await page.getByRole('button', { name: 'Apply preset' }).click();
    await page.waitForFunction(() => document.getElementById('params-state')?.textContent?.includes('Preset applied'), null, { timeout: 15000 }).catch(() => {});
    check(((await page.locator('#params-state').textContent()) || '').includes('Preset applied'), 'preset apply status');
    const paramCount = await page.locator('.param-input').count();
    check(paramCount >= 21, 'param inputs ' + paramCount);

    await page.getByRole('tab', { name: 'Live simulation' }).click();
    const survival = (await page.locator('#survival-text').textContent()) || '';
    check(/Survives|Starving/.test(survival), 'survival status missing');
    const demoButtons = await page.locator('[data-demo]').count();
    check(demoButtons === 4, 'demo scenario buttons ' + demoButtons);
    await page.locator('[data-demo="baseline"]').click();
    await page.waitForFunction(() => document.getElementById('demo-state')?.textContent?.includes('complete'), null, { timeout: 60000 }).catch(() => {});
    check(((await page.locator('#demo-state').textContent()) || '').includes('complete'), 'single demo scenario did not complete');
    check((await page.locator('#compare-body tr').count()) >= 1, 'comparison row missing after single scenario');

    await page.locator('#btn-compare').click();
    await page.waitForFunction(() => document.getElementById('demo-state')?.textContent?.includes('Key comparison complete'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#demo-state').textContent()) || '').includes('Key comparison complete'), 'comparison did not complete');
    const compareRows = await page.locator('#compare-body tr').count();
    check(compareRows === 4, 'comparison rows ' + compareRows);
    const verdicts = await page.locator('#compare-body tr td:last-child').allTextContents();
    check(verdicts.length === 4 && verdicts.every((v) => v === 'Survives' || v === 'Collapse'), 'comparison verdicts missing');
    check(verdicts.includes('Survives'), 'comparison shows no surviving scenario');
    await page.screenshot({ path: path.join(artifacts, 'comparison.png'), fullPage: true });

    await page.locator('#btn-phase').click();
    await page.waitForFunction(() => document.getElementById('sweep-state')?.textContent?.includes('Sweep complete'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#sweep-state').textContent()) || '').includes('Sweep complete'), 'phase map did not complete');
    let csvVisible = true;
    try {
      await page.locator('#csv-link').waitFor({ state: 'visible', timeout: 30000 });
    } catch (e) {
      csvVisible = false;
    }
    check(csvVisible, 'CSV link not visible');
    let nonBlank = false;
    for (let i = 0; i < 25 && !nonBlank; i++) {
      nonBlank = await page.evaluate(() => {
        const c = document.getElementById('heatmap');
        if (!c) return false;
        const data = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;
        for (let j = 0; j < data.length; j += 4) {
          if (data[j] || data[j + 1] || data[j + 2]) return true;
        }
        return false;
      });
      if (!nonBlank) await page.waitForTimeout(200);
    }
    check(nonBlank, 'heatmap blank');
    await page.screenshot({ path: path.join(artifacts, 'phase-map.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Engineering progress' }).click();
    await page.waitForSelector('#docnav .docbtn', { state: 'visible' });
    const docCount = await page.locator('#docnav .docbtn').count();
    check(docCount === 6, 'doc buttons ' + docCount);
    await page.getByRole('tab', { name: 'ISSUES' }).click();
    await page.waitForTimeout(300);
    const docText = (await page.locator('#work-doc').textContent()) || '';
    check(docText.length > 10, 'work doc empty');
    await page.screenshot({ path: path.join(artifacts, 'engineering.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Live simulation' }).click();
    const before = (await page.locator('#clock').textContent()) || '';
    await page.locator('#btn-play').click();
    const label = ((await page.locator('#btn-play').textContent()) || '').trim();
    check(label === 'Play' || label === 'Pause', 'play label ' + label);
    await page.getByRole('button', { name: 'Step' }).click();
    await page.waitForTimeout(300);
    const afterStep = (await page.locator('#clock').textContent()) || '';
    check(before !== afterStep, 'step did not advance clock');
    await page.getByRole('button', { name: 'Reset' }).click();
    await page.waitForTimeout(300);
    const afterReset = (await page.locator('#clock').textContent()) || '';
    check(/step\s+0\b/.test(afterReset), 'reset did not zero step: ' + afterReset);
  } catch (e) {
    failures.push(String(e.stack || e));
  } finally {
    await context.close();
    await browser.close();
  }

  for (const err of consoleErrors) failures.push('console error: ' + err);
  if (failures.length) {
    console.error('ALS UAT failures:');
    for (const f of failures) console.error(' - ' + f);
    process.exit(1);
  }
  console.log('als dashboard UAT: ok');
})();

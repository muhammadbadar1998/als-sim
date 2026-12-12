const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const base = process.env.ALS_BASE_URL || 'http://127.0.0.1:18181';
const artifacts = process.env.ALS_UAT_ARTIFACTS || 'output/uat';
const failures = [];
const check = (cond, msg) => { if (!cond) failures.push(msg); };
fs.mkdirSync(artifacts, { recursive: true });

async function waitStableRows(page, selector, minRows, polls = 2, waitMs = 250) {
  let prev = -1;
  let stable = 0;
  let count = -1;
  for (let i = 0; i < 60; i++) {
    count = await page.locator(selector).count();
    if (count >= minRows) {
      if (count === prev) stable += 1;
      else stable = 0;
      prev = count;
      if (stable >= polls) return count;
    }
    await page.waitForTimeout(waitMs);
  }
  return Math.max(prev, count);
}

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
    check((((await page.locator('#stat-attach').textContent()) || '')).includes('%'), 'motor attach stat empty');
    check(/\d/.test((await page.locator('#stat-motoratp').textContent()) || ''), 'motor ATP stat empty');
    check((((await page.locator('#stat-stress').textContent()) || '')).length > 0, 'mean stress stat empty');
    check((((await page.locator('#stat-size').textContent()) || '')).length > 0, 'mean size stat empty');
    check(/\d/.test((await page.locator('#stat-fused').textContent()) || ''), 'fusion events stat empty');
    check(/\d/.test((await page.locator('#stat-fissioned').textContent()) || ''), 'fission events stat empty');
    check(/\d/.test((await page.locator('#stat-breaks').textContent()) || ''), 'track breaks stat empty');
    check(/\d/.test((await page.locator('#stat-activity').textContent()) || ''), 'distal activity stat empty');
    check(/\d/.test((await page.locator('#stat-docked').textContent()) || ''), 'docked mitochondria stat empty');
    check(/\d/.test((await page.locator('#stat-stationary').textContent()) || ''), 'stationary fraction stat empty');
    const clock0 = (await page.locator('#clock').textContent()) || '';
    check(/step\s+\d+/.test(clock0), 'clock missing step');
    check(((await page.locator('#compare-body').textContent()) || '').includes('No runs yet'), 'comparison empty state');
    check(((await page.locator('#heat-data-body').textContent()) || '').includes('No sweep yet'), 'phase map empty state');
    check(await page.locator('#btn-demo-cancel').isHidden(), 'cancel visible while idle');
    check(await page.locator('#csv-link').isHidden(), 'csv link visible before sweep');
    await page.locator('#btn-demo-start').focus();
    check(await page.evaluate(() => document.activeElement === document.getElementById('btn-demo-start')), 'demo start not focusable');
    await page.screenshot({ path: path.join(artifacts, 'live.png'), fullPage: true });

    check((await page.locator('.tab').count()) === 5, 'expected 5 workspace tabs');
    await page.getByRole('tab', { name: 'Parameters & Calibration' }).click();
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
    await page.waitForFunction(() => document.querySelectorAll('.ev-badge').length > 0, null, { timeout: 10000 }).catch(() => {});
    check((await page.locator('.ev-badge').count()) > 0, 'evidence badges missing on parameter rows');
    await page.fill('#param-search', 'stmn2');
    const filteredParams = await page.locator('.param-row').count();
    check(filteredParams >= 1 && filteredParams < paramCount, 'param search filter failed: ' + filteredParams + ' vs ' + paramCount);
    await page.fill('#param-search', '');
    check((await page.locator('.param-input').count()) === paramCount, 'clearing param search did not restore params');

    await page.getByRole('tab', { name: 'Live Lab' }).click();
    const survival = (await page.locator('#survival-text').textContent()) || '';
    check(/Survives|Starving/.test(survival), 'survival status missing');
    const demoButtons = await page.locator('[data-demo]').count();
    check(demoButtons === 4, 'demo scenario buttons ' + demoButtons);
    await page.locator('[data-demo="baseline"]').click();
    await page.waitForFunction(() => document.getElementById('demo-state')?.textContent?.includes('complete'), null, { timeout: 60000 }).catch(() => {});
    check(((await page.locator('#demo-state').textContent()) || '').includes('complete'), 'single demo scenario did not complete');
    check((await page.locator('#compare-body tr').count()) >= 1, 'comparison row missing after single scenario');

    check((await page.locator('.demo-step').count()) === 4, 'guided step strip missing');
    await page.locator('#btn-demo-start').click();
    await page.waitForFunction(() => (document.getElementById('demo-state')?.textContent || '').includes('Running'), null, { timeout: 15000 }).catch(() => {});
    const guidedLabels = ['Healthy', 'ALS-like', 'Release the brake', 'Dual rescue'];
    for (let i = 0; i < guidedLabels.length; i++) {
      const label = guidedLabels[i];
      await page.waitForFunction(
        (want) => (document.getElementById('demo-state')?.textContent || '').includes('Demo complete: ' + want + '.'),
        label,
        { timeout: 90000 },
      ).catch(() => {});
      check(((await page.locator('#demo-state').textContent()) || '').includes('Demo complete: ' + label + '.'), 'guided step ' + label);
      check((await page.locator('.demo-step.is-done').count()) === i + 1, 'guided step not marked done: ' + label);
      const evText = ((await page.locator('#demo-evidence').textContent()) || '').trim();
      check(evText.length > 0, 'beat ' + (i + 1) + ' evidence line empty');
      await page.screenshot({ path: path.join(artifacts, 'beat-' + (i + 1) + '.png'), fullPage: true });
      if (i < guidedLabels.length - 1) {
        await page.locator('#btn-demo-next').click();
      }
    }
    check((await page.locator('#compare-body tr').count()) === 4, 'guided comparison rows');
    check((await page.locator('.demo-step.is-done').count()) === 4, 'guided steps not all done');
    check((await page.locator('.demo-step.is-active').count()) === 0, 'guided active step remains');
    check(await page.locator('#takeaway').isVisible(), 'takeaway not visible');
    const takeaway = (await page.locator('#takeaway').textContent()) || '';
    check(/ATP/.test(takeaway), 'takeaway missing ATP');
    const kymoInfo = await page.evaluate(() => {
      const c = document.getElementById('kymo');
      const d = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;
      let colored = 0;
      for (let i = 0; i < d.length; i += 4) {
        if (Math.abs(d[i] - 11) + Math.abs(d[i + 1] - 14) + Math.abs(d[i + 2] - 17) > 30) colored++;
      }
      return { colored: colored, w: c.width, h: c.height, scrub: document.getElementById('scrub').value, label: document.getElementById('scrub-label').textContent };
    });
    check(kymoInfo.colored > 100, 'kymograph blank after guided demo: ' + kymoInfo.colored);
    check(await page.locator('#btn-demo-cancel').isHidden(), 'cancel still visible after demo');
    await page.screenshot({ path: path.join(artifacts, 'demo-guided.png'), fullPage: true });

    await page.locator('#btn-compare').click();
    await page.waitForFunction(() => document.getElementById('demo-state')?.textContent?.includes('Key comparison complete'), null, { timeout: 180000 }).catch(() => {});
    check(((await page.locator('#demo-state').textContent()) || '').includes('Key comparison complete'), 'comparison did not complete');
    const compareRows = await page.locator('#compare-body tr').count();
    check(compareRows === 4, 'comparison rows ' + compareRows);
    const nValues = await page.locator('#compare-body tr td:nth-child(2)').allTextContents();
    check(nValues.length === 4 && nValues.every((v) => v.trim() === '10'), 'comparison n column: ' + nValues.join(','));
    const verdicts = await page.locator('#compare-body tr td:last-child').allTextContents();
    check(verdicts.length === 4 && verdicts.every((v) => v === 'Survives' || v === 'Collapse'), 'comparison verdicts missing');
    check(verdicts.includes('Survives'), 'comparison shows no surviving scenario');
    check(await page.locator('#paired-wrap').isVisible(), 'paired effects table hidden');
    check((await page.locator('#paired-body tr').count()) === 4, 'paired effect rows');
    const pairedText = (await page.locator('#paired-body').textContent()) || '';
    check(/ALS-like/.test(pairedText), 'paired effect labels missing');
    check(/Dual rescue - Release the brake/.test(pairedText), 'direct dual minus release pair missing');
    const finalTakeaway = (await page.locator('#takeaway').textContent()) || '';
    check(/Dual rescue minus Release the brake/.test(finalTakeaway), 'takeaway missing direct dual minus release text');
    check(!/combination beat|beats single intervention/i.test(finalTakeaway), 'takeaway still claims a combination win');
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.locator('#btn-compare-csv').click({ timeout: 60000 }),
    ]);
    check(download.suggestedFilename() === 'als-comparison.csv', 'comparison csv filename: ' + download.suggestedFilename());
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
          if (Math.abs(data[j] - 11) + Math.abs(data[j + 1] - 14) + Math.abs(data[j + 2] - 17) > 30) return true;
        }
        return false;
      });
      if (!nonBlank) await page.waitForTimeout(200);
    }
    check(nonBlank, 'heatmap blank');
    let heatRows = 0;
    for (let i = 0; i < 50 && heatRows !== 25; i++) {
      heatRows = await page.locator('#heat-data-body tr').count();
      if (heatRows !== 25) await page.waitForTimeout(200);
    }
    check(heatRows === 25, 'heat data rows ' + heatRows);
    const thresholdText = (await page.locator('#heat-threshold-label').textContent()) || '';
    check(/threshold/i.test(thresholdText), 'threshold label missing: ' + thresholdText);
    check((await page.locator('#boundary-body tr').count()) === 5, 'boundary rows');
    check(await page.locator('#runs-csv-link').isVisible(), 'runs csv link not visible');
    await page.screenshot({ path: path.join(artifacts, 'phase-map.png'), fullPage: true });

    await page.locator('[data-heat-mode="survival"]').click();
    check(((await page.locator('#heat-threshold-label').textContent()) || '').includes('0.50'), 'survival legend label');
    const firstHeat = (await page.locator('#heat-data-body tr').first().textContent()) || '';
    check(/%/.test(firstHeat), 'heat data missing survival percent');
    await page.screenshot({ path: path.join(artifacts, 'phase-survival.png'), fullPage: true });
    await page.locator('[data-heat-mode="mean"]').click();

    await page.getByRole('tab', { name: 'Parameters & Calibration' }).click();
    await page.waitForFunction(() => document.querySelectorAll('#validation-targets-body tr').length >= 9, null, { timeout: 15000 }).catch(() => {});
    const targetRows = await page.locator('#validation-targets-body tr').count();
    check(targetRows >= 9, 'validation target rows ' + targetRows);
    const targetText = (await page.locator('#validation-targets-body').textContent()) || '';
    check(targetText.includes('not measured'), 'validation targets fabricated observed values');
    check(((await page.locator('#validation-targets-state').textContent()) || '').includes('external targets'), 'validation targets status missing');
    const specCount = await page.evaluate(async () => {
      const r = await fetch('/api/params', { headers: { Accept: 'application/json' } });
      const j = await r.json();
      return (j.specs || []).length;
    });
    let calRows = 0;
    for (let i = 0; i < 50 && calRows !== specCount; i++) {
      calRows = await page.locator('#calibration-body tr').count();
      if (calRows !== specCount) await page.waitForTimeout(200);
    }
    check(calRows === specCount, 'calibration rows ' + calRows + ' want ' + specCount);
    check((await page.locator('#repro-body tr').count()) === 4, 'repro rows');
    check((await page.locator('#validation-boundary-body tr').count()) === 5, 'validation boundary rows');
    check((await page.locator('#validation-paired-body tr').count()) === 4, 'validation paired rows');
    const reproDetail = (await page.locator('#repro-detail').textContent()) || '';
    check(/Latest sweep/.test(reproDetail), 'repro detail missing sweep');
    check(/Wall time/.test(reproDetail), 'repro detail missing wall time');
    const reportPromise = page.waitForEvent('download');
    await page.locator('#btn-validation-report').click();
    const report = await reportPromise;
    check(report.suggestedFilename() === 'als-validation.md', 'validation report filename: ' + report.suggestedFilename());
    await page.screenshot({ path: path.join(artifacts, 'validation.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Runs & Reproducibility' }).click();
    let runRows = 0;
    for (let i = 0; i < 60 && runRows < 2; i++) {
      runRows = await page.locator('#runs-body tr').count();
      if (runRows < 2) await page.waitForTimeout(250);
    }
    check(runRows >= 2, 'saved run rows ' + runRows);
    const runsText = (await page.locator('#runs-body').textContent()) || '';
    check(/comparison/.test(runsText), 'comparison run missing');
    check(/sweep/.test(runsText), 'sweep run missing');
    await waitStableRows(page, '#runs-body tr', 2);
    await page.locator('#runs-body tr').filter({ hasText: 'comparison' }).first().getByRole('button', { name: 'View' }).click({ timeout: 60000 });
    await page.waitForSelector('#run-detail-wrap', { state: 'visible', timeout: 15000 }).catch(() => {});
    check(await page.locator('#run-detail-wrap').isVisible(), 'run detail hidden');
    let detailRows = 0;
    for (let i = 0; i < 60 && detailRows !== 4; i++) {
      detailRows = await page.locator('#run-detail-body tr').count();
      if (detailRows !== 4) await page.waitForTimeout(100);
    }
    check(detailRows === 4, 'run detail rows ' + detailRows);
    await page.locator('#btn-run-use').click();
    const useState = (await page.locator('#run-detail-state').textContent()) || '';
    check(/Loaded .* into Validation/.test(useState), 'use in validation status');
    check((await page.locator('#repro-body tr').count()) === 4, 'stored run not loaded into validation');
    await page.getByRole('tab', { name: 'Runs & Reproducibility' }).click();
    await page.locator('#btn-run-replay').click();
    await page.waitForFunction(() => document.getElementById('demo-state')?.textContent?.includes('Key comparison complete'), null, { timeout: 180000 }).catch(() => {});
    check(((await page.locator('#demo-state').textContent()) || '').includes('Key comparison complete'), 'replay did not complete');
    await page.getByRole('tab', { name: 'Runs & Reproducibility' }).click();
    let replayRows = 0;
    for (let i = 0; i < 60 && replayRows < 3; i++) {
      replayRows = await page.locator('#runs-body tr').count();
      if (replayRows < 3) await page.waitForTimeout(250);
    }
    check(replayRows >= 3, 'replayed run not saved: ' + replayRows);
    await waitStableRows(page, '#runs-body tr', 3);
    await page.locator('#runs-body tr').filter({ hasText: 'comparison' }).first().getByRole('button', { name: 'View' }).click({ timeout: 60000 });
    await page.waitForTimeout(800);
    await page.waitForFunction(() => document.querySelectorAll('#run-detail-body tr').length === 4, null, { timeout: 15000 }).catch(() => {});
    await page.waitForFunction(() => document.querySelectorAll('#run-compare-select option').length > 1, null, { timeout: 15000 }).catch(() => {});
    await page.selectOption('#run-compare-select', { index: 1 });
    await page.waitForTimeout(200);
    await page.locator('#btn-run-compare').click();
    let runCompareRows = 0;
    for (let i = 0; i < 60 && runCompareRows !== 4; i++) {
      runCompareRows = await page.locator('#run-compare-body tr').count();
      if (runCompareRows !== 4) await page.waitForTimeout(100);
    }
    if (runCompareRows !== 4) {
      const cmpState = (await page.locator('#run-compare-state').textContent()) || '';
      check(false, 'compare rows ' + runCompareRows + ': ' + cmpState);
    }
    check(/Delta/.test(((await page.locator('#run-compare-head').textContent()) || '')), 'compare head missing delta');
    page.once('dialog', (d) => d.accept());
    await page.locator('#btn-run-delete').click();
    let deletedRows = 0;
    for (let i = 0; i < 60 && deletedRows !== 2; i++) {
      deletedRows = await page.locator('#runs-body tr').count();
      if (deletedRows !== 2) await page.waitForTimeout(250);
    }
    check(deletedRows === 2, 'run delete did not remove: ' + deletedRows);
    await page.screenshot({ path: path.join(artifacts, 'runs.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Experiments' }).click();
    await page.locator('[data-explore="ablation"]').click();
    check(((await page.locator('#eda-state').textContent()) || '').includes('No ablation yet'), 'explore empty state');
    await page.fill('#eda-seeds', '2');
    await page.fill('#eda-duration', '20');
    await page.locator('#eda-form').evaluate((f) => f.requestSubmit());
    await page.waitForFunction(() => document.getElementById('eda-state')?.textContent?.includes('Ablation complete'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#eda-state').textContent()) || '').includes('Ablation complete'), 'explore ablation did not complete');
    check((await page.locator('#eda-ablation-body tr').count()) === 20, 'explore group rows');
    check((await page.locator('#eda-delta-body tr').count()) === 16, 'explore delta rows');
    check((await page.locator('#eda-ttt-body tr').count()) === 20, 'explore time rows');
    check((await page.locator('#eda-correlation-body tr').count()) === 10, 'explore correlation rows');
    check((await page.locator('#eda-scenario option').count()) === 4, 'explore scenario options');
    let edaNonBlank = false;
    for (let i = 0; i < 25 && !edaNonBlank; i++) {
      edaNonBlank = await page.evaluate(() => {
        const c = document.getElementById('eda-distribution');
        if (!c) return false;
        const data = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;
        for (let j = 0; j < data.length; j += 4) {
          if (Math.abs(data[j] - 11) + Math.abs(data[j + 1] - 14) + Math.abs(data[j + 2] - 17) > 30) return true;
        }
        return false;
      });
      if (!edaNonBlank) await page.waitForTimeout(200);
    }
    check(edaNonBlank, 'explore distribution blank');
    await page.locator('#eda-summary-csv').waitFor({ state: 'visible', timeout: 15000 }).catch(() => {});
    check(await page.locator('#eda-summary-csv').isVisible(), 'explore summary csv link hidden');
    check(await page.locator('#eda-runs-csv').isVisible(), 'explore per-run csv link hidden');
    check(await page.locator('#eda-report').isVisible(), 'explore report link hidden');
    await page.screenshot({ path: path.join(artifacts, 'explore.png'), fullPage: true });

    for (const group of ['sensitivity', 'energy', 'scope', 'confirmation', 'ablation']) {
      await page.locator('[data-explore="' + group + '"]').click();
      const visibleGroups = await page.locator('.explore-group:not([hidden])').count();
      check(visibleGroups === 1, group + ' visible groups ' + visibleGroups);
      check(await page.locator('[data-explore-group="' + group + '"]').isVisible(), group + ' group hidden');
      check((await page.locator('[data-explore="' + group + '"]').getAttribute('aria-pressed')) === 'true', group + ' aria-pressed');
      check((await page.evaluate(() => location.hash)) === '#explore-' + group, group + ' hash');
      await page.screenshot({ path: path.join(artifacts, 'explore-' + group + '.png'), fullPage: true });
    }
    await page.locator('[data-explore="confirmation"]').click();

    check(((await page.locator('#conf-state').textContent()) || '').includes('No confirmation run yet'), 'confirmation empty state');
    await page.fill('#conf-seeds', '1');
    await page.fill('#conf-duration', '1');
    await page.locator('#conf-form').evaluate((f) => f.requestSubmit());
    await page.waitForFunction(() => document.getElementById('conf-state')?.textContent?.includes('Confirmation complete'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#conf-state').textContent()) || '').includes('Confirmation complete'), 'confirmation did not complete');
    check((await page.locator('#conf-decision-body tr').count()) === 4, 'confirmation decisions');
    const decisionLog = (await page.locator('#conf-decision-log').textContent()) || '';
    check(decisionLog.includes('Decision log (pre-registered)') && decisionLog.includes('Seed block'), 'confirmation decision log missing');
    check((await page.locator('#conf-effect-body tr').count()) === 12, 'confirmation effects');
    check((await page.locator('#conf-mde-body tr').count()) === 4, 'confirmation MDE rows');
    check(await page.locator('#conf-csv').isVisible(), 'confirmation csv link hidden');
    const linkStatus = async (sel) =>
      page.evaluate(async (s) => {
        const el = document.querySelector(s);
        if (!el || !el.href) return 0;
        const r = await fetch(el.href);
        return r.status;
      }, sel);
    check((await linkStatus('#conf-csv')) === 200, 'confirmation csv link broken');
    check((await linkStatus('#conf-report')) === 200, 'confirmation report link broken');
    await page.screenshot({ path: path.join(artifacts, 'confirmation.png'), fullPage: true });

    await page.locator('[data-explore="scope"]').click();
    check(((await page.locator('#scope-state').textContent()) || '').includes('No scope grid yet'), 'scope empty state');
    await page.fill('#scope-seeds', '2');
    await page.fill('#scope-duration', '1');
    await page.locator('#scope-form').evaluate((f) => f.requestSubmit());
    await page.waitForFunction(() => document.getElementById('scope-state')?.textContent?.includes('Complete:'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#scope-state').textContent()) || '').includes('Complete:'), 'scope grid did not complete');
    check((await page.locator('#scope-body tr').count()) === 18, 'scope cells');
    check((await page.locator('#scope-effect-body tr').count()) === 7, 'scope effects');
    check(((await page.locator('#scope-decision').textContent()) || '').includes('Decision:'), 'scope decision missing');
    check(await page.locator('#scope-csv').isVisible(), 'scope csv link hidden');
    check((await linkStatus('#scope-csv')) === 200, 'scope csv link broken');
    check((await linkStatus('#scope-report')) === 200, 'scope report link broken');
    await page.screenshot({ path: path.join(artifacts, 'scope.png'), fullPage: true });

    await page.locator('[data-explore="energy"]').click();
    await page.fill('#gly-seeds', '1');
    await page.fill('#gly-duration', '1');
    await page.locator('#gly-form').evaluate((f) => f.requestSubmit());
    await page.waitForFunction(() => document.getElementById('gly-state')?.textContent?.includes('Glycolysis run complete'), null, { timeout: 120000 }).catch(() => {});
    check(((await page.locator('#gly-state').textContent()) || '').includes('Glycolysis run complete'), 'glycolysis did not complete');
    check((await page.locator('#gly-body tr').count()) === 8, 'glycolysis cells');
    check((await page.locator('#gly-effect-body tr').count()) === 8, 'glycolysis effects');
    check(await page.locator('#gly-csv').isVisible(), 'glycolysis csv link hidden');
    check((await linkStatus('#gly-csv')) === 200, 'glycolysis csv link broken');
    check((await linkStatus('#gly-report')) === 200, 'glycolysis report link broken');
    await page.screenshot({ path: path.join(artifacts, 'glycolysis.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Guide & Engineering' }).click();
    await page.locator('#about-expert').click();
    check(await page.locator('#about-expert-copy').isVisible(), 'expert about copy hidden');
    check(await page.locator('#about-lay-copy').isHidden(), 'lay about copy still visible');
    check((await page.locator('#about-expert').getAttribute('aria-pressed')) === 'true', 'expert toggle aria-pressed');
    await page.screenshot({ path: path.join(artifacts, 'about-expert.png'), fullPage: true });
    await page.locator('#about-lay').click();
    check(await page.locator('#about-lay-copy').isVisible(), 'lay about copy hidden after toggle');

    await page.getByRole('tab', { name: 'Experiments' }).click();
    await page.locator('[data-explore="sweep"]').click();
    await page.fill('#sw-stmn2-steps', '5');
    await page.fill('#sw-snph-steps', '5');
    await page.fill('#sw-duration', '600');
    await page.fill('#sw-replicates', '1');
    await page.fill('#sw-mito', '50');
    await page.locator('#sweep-form').evaluate((f) => f.requestSubmit());
    await page.locator('#btn-sweep-cancel').waitFor({ state: 'visible', timeout: 15000 });
    await page.locator('#btn-sweep-cancel').click();
    await page.waitForFunction(() => document.getElementById('sweep-state')?.textContent?.includes('Sweep cancelled'), null, { timeout: 30000 }).catch(() => {});
    check(((await page.locator('#sweep-state').textContent()) || '').includes('Sweep cancelled'), 'sweep did not cancel');
    check(await page.locator('#csv-link').isHidden(), 'csv link visible after cancel');
    check(await page.locator('#runs-csv-link').isHidden(), 'runs csv visible after cancel');
    await page.screenshot({ path: path.join(artifacts, 'sweep-cancelled.png'), fullPage: true });

    await page.getByRole('tab', { name: 'Guide & Engineering' }).click();
    await page.locator('[data-guide="engineering"]').click();
    await page.waitForSelector('#docnav .docbtn', { state: 'visible' });
    const docCount = await page.locator('#docnav .docbtn').count();
    check(docCount === 6, 'doc buttons ' + docCount);
    await page.getByRole('tab', { name: 'ISSUES' }).click();
    await page.waitForTimeout(300);
    const docText = (await page.locator('#work-doc').textContent()) || '';
    check(docText.length > 10, 'work doc empty');
    await page.screenshot({ path: path.join(artifacts, 'engineering.png'), fullPage: true });

    await page.locator('#btn-theme').click();
    check((await page.evaluate(() => document.documentElement.dataset.theme)) === 'light', 'theme toggle to light failed');
    await page.screenshot({ path: path.join(artifacts, 'light-theme.png'), fullPage: true });
    await page.locator('#btn-theme').click();
    check((await page.evaluate(() => !document.documentElement.dataset.theme)), 'theme toggle back to dark failed');

    await page.evaluate(() => document.body.focus());
    await page.keyboard.press('?');
    check(await page.evaluate(() => !!document.getElementById('shortcuts-dialog')?.open), 'shortcuts dialog did not open via ?');
    await page.keyboard.press('Escape');
    check(await page.evaluate(() => !document.getElementById('shortcuts-dialog')?.open), 'shortcuts dialog did not close via Escape');
    await page.keyboard.press('3');
    check((await page.locator('#tab-params-btn').getAttribute('aria-selected')) === 'true', 'shortcut 3 did not select Parameters & Calibration');
    await page.keyboard.press('1');
    check((await page.locator('#tab-live-btn').getAttribute('aria-selected')) === 'true', 'shortcut 1 did not select Live Lab');

    await page.getByRole('tab', { name: 'Live Lab' }).click();
    const before = (await page.locator('#clock').textContent()) || '';
    await page.locator('#btn-play').click();
    const label = ((await page.locator('#btn-play').textContent()) || '').trim();
    check(label === 'Play' || label === 'Pause', 'play label ' + label);
    await page.locator('#btn-step').click();
    await page.waitForTimeout(300);
    const afterStep = (await page.locator('#clock').textContent()) || '';
    check(before !== afterStep, 'step did not advance clock');
    await page.locator('#btn-reset').click();
    await page.waitForTimeout(500);
    const afterReset = (await page.locator('#clock').textContent()) || '';
    check(/step\s+0\b/.test(afterReset), 'reset did not zero step: ' + afterReset);
    check((await page.locator('#scrub').inputValue()) === '0', 'scrubber did not reset');
    check(await page.locator('#scrub').isDisabled(), 'scrubber not disabled after reset');

    for (const [name, width, height] of [['small', 1280, 720], ['mobile', 390, 844]]) {
      const rctx = await browser.newContext({ viewport: { width, height } });
      const rp = await rctx.newPage();
      rp.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(name + ' console error: ' + m.text()); });
      rp.on('pageerror', (e) => consoleErrors.push(name + ' pageerror: ' + e.message));
      await rp.goto(base + '/', { waitUntil: 'domcontentloaded' });
      await rp.waitForTimeout(600);
      const overflow = await rp.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1);
      check(overflow, name + ' horizontal overflow');
      check(await rp.locator('#btn-demo-start').isVisible(), name + ' demo start hidden');
      check(await rp.locator('#btn-phase').isVisible(), name + ' phase button hidden');
      check(await rp.locator('#tab-experiments-btn').isVisible(), name + ' experiments tab hidden');
      check(await rp.locator('#tab-params-btn').isVisible(), name + ' params tab hidden');
      check(await rp.locator('#tab-runs-btn').isVisible(), name + ' runs tab hidden');
      check(await rp.locator('#tab-guide-btn').isVisible(), name + ' guide tab hidden');
      await rp.screenshot({ path: path.join(artifacts, name + '.png'), fullPage: true });
      await rctx.close();
    }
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

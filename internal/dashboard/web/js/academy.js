import { $, hooks, postJSON, setStatus, state } from './state.js';
import { canvasPalette } from './theme.js';

const PART_INFO = {
  soma: 'Soma (cell body, x = 0): the factory in your spine where the neuron builds fresh batteries (mitochondria) and recycles broken ones.',
  axon: 'Axon (0 to 2000+ um): a microscopic power cable up to 1 meter long in humans. Inside run parallel railway tracks called microtubules.',
  nmj: 'NMJ (Neuromuscular Junction, x = L): the plug connecting the nerve to a muscle fiber. If local ATP energy drops below 1.50 mM and health falls below 0.50, the muscle loses power (collapse).',
  mito: 'Mitochondria: rechargeable battery packs riding the rails. Healthy ones generate ATP; damaged ones produce almost nothing and can leak harmful ROS.',
  stmn2: 'STMN2 (Stathmin-2): the track maintenance crew. Healthy TDP-43 keeps STMN2 high. In most ALS cases, STMN2 drops, tracks fray, and cargo stalls.',
  snph: 'SNPH (Syntaphilin): the parking brake that bolts mitochondria to the rail. Too tight locks batteries away from the NMJ; too loose drops distal retention.',
};

const MODULES = [
  {
    id: 'cable',
    num: '01',
    title: 'The 1-Meter Power Cable',
    subtitle: 'Why a tiny nerve cell can starve at one end',
    body: [
      'A motor neuron is the cell that tells a muscle to move. Unlike round skin cells, its shape is absurd: its control room (the soma) sits in your spine, while its cable (the axon) can stretch a full meter down to a muscle in your foot.',
      'Scaled up to human proportions, if the cell body were the size of a basketball, the axon cable would stretch several miles down the highway.',
      'Where the cable plugs into the muscle is the neuromuscular junction (NMJ). Firing that plug takes nonstop energy in the form of ATP (the cell currency for energy).',
      'In ALS, the far end (the NMJ) often unplugs and shrinks backward long before the cell body dies. Biologists call this dying-back neuropathy.',
    ],
    analogy: 'Think of a power plant (soma) supplying a distant town (NMJ) along a single long railway. In ALS, the lights flicker out in the distant town first because fuel trains stop arriving in time.',
    callout: 'Click any part label below the diagram, then adjust STMN2, SNPH, and ROS to watch the toy railway react right away.',
  },
  {
    id: 'machinery',
    num: '02',
    title: 'Tracks, Batteries, Motors & Brakes',
    subtitle: 'The four machines inside every axon',
    body: [
      'Microtubules are parallel railway lanes running the length of the axon. Because they are dynamic polymers, they occasionally fray and snap. STMN2 (stathmin-2) is the repair foreman that slows track breakdown and speeds repair. In over 97% of ALS cases, the nuclear protein TDP-43 mislocalizes, causing broken STMN2 RNA and severe STMN2 loss.',
      'Mitochondria are mobile battery packs that manufacture ATP as they travel. Two motor proteins pull them: kinesin walks outward toward the muscle (anterograde), and dynein walks back to the cell body (retrograde) to recycle worn-out batteries.',
      'SNPH (syntaphilin) is the parking brake. It locks mitochondria onto the track near busy areas so they stay put and power local work. When SNPH is cranked up too high, batteries sit parked in the middle of the cable and never reach the starving NMJ.',
      'PCr (phosphocreatine) is an optional fast-diffusing reserve battery, and glycolysis is a backup emergency generator that makes a small amount of ATP locally (plus lactate).',
    ],
    analogy: 'Imagine electric delivery vans (mitochondria) on an 8-lane highway (microtubules). STMN2 fixes potholes. Kinesin drives east to the city (NMJ); dynein drives west to the scrapyard. SNPH is the emergency parking brake.',
    callout: 'Try dragging SNPH up to 0.90 in the sandbox below: traffic freezes into vertical parked stripes even when tracks look healthy.',
  },
  {
    id: 'coupled',
    num: '03',
    title: 'Coupled v7 Biophysics',
    subtitle: 'Calcium, "Zombie Mitochondria" ROS, and irreversible retraction',
    body: [
      'Older toy models treated ATP, tracks, and mitochondria as simple one-way pipes. Real axons have feedback loops, and v7 adds five coupled loops you can turn on and compare:',
      '1. Synaptic Ca2+ and Miro1 arrest: Heavy muscle firing lets calcium (Ca2+) flood in. Healthy mitochondria soak up Ca2+, and the sensor protein Miro1 briefly pauses kinesin so batteries stop where demand is highest (Wang & Schwarz, Cell 2009). Excess Ca2+ also hurts tracks.',
      '2. "Zombie Mitochondria" ROS cascade: Damaged mitochondria leak reactive oxygen species (ROS, chemical exhaust). Without clearance, ROS hurts neighboring batteries and tracks, triggering more ROS leak (ROS-induced ROS release, Zorov et al., Physiol Rev 2014).',
      '3. ATP-coupled track repair and Michaelis-Menten motors: Fixing broken rails and running motors both cost ATP. When energy dips below repair thresholds, tracks stop healing and motors slow down, creating a vicious spiral.',
      '4. Irreversible NMJ retraction: When the terminal stays starved long enough, it physically pulls back (dies back). Even if you rescue STMN2 later, lost axon length stays retracted in the model.',
      '5. Selective vulnerability (FF vs S): Fast-fatigable (FF) motor neurons have long cables, heavy firing, and huge demand, so they fail early. Slow / oculomotor (S) neurons have shorter cables, lower demand, and stronger Ca2+ buffering.',
    ],
    analogy: 'One stalled engine leaking acid onto the road rusts nearby engines and potholes the lane. If the road repair crew runs out of fuel too, a small breakdown turns into a total highway shutdown.',
    callout: 'Our v7 experiments uncovered a genuine feedback trap: unbuffered ROS leak (0.40) with zero mitophagy kills even healthy STMN2=0.85 axons in under 480 s.',
  },
  {
    id: 'reading',
    num: '04',
    title: 'Reading the Simulator Like a Scientist',
    subtitle: 'Turn colors, streaks, and confidence intervals into meaning',
    body: [
      'Axon Lanes shows one snapshot of the whole cable from soma (left) to NMJ (right). Colors show what each battery is doing: green = heading to NMJ, blue = returning to soma, yellow = parked by SNPH, orange = jammed at a broken rail.',
      'Kymograph stacks those snapshots over time (top = older, bottom = newer). A diagonal line going down-right is a healthy battery moving outward. A vertical bar is a stalled or parked battery stuck in one spot.',
      'Zoomable Microscope lets you zoom into 100 to 400 um of cable, see individual rod-shaped mitochondria plus red ROS / cyan Ca2+ glow, click any mitochondrion to inspect its exact health/SNPH/ATP/reason, or switch to Laser sever to snap a track live.',
      'Twin Axons runs two alternate universes side by side on the exact same random seed. That removes lucky-roll noise so every difference (B minus A) comes from your treatment.',
      'Evidence classes keep us honest: published values come from peer-reviewed papers, while proxies (like exact stress or demand rates) are labeled honestly so nobody mistakes a model observation for a clinical prediction.',
    ],
    analogy: 'One random run is like flipping a coin three times. Running 20 to 40 matched seeds with a 95% confidence interval (95% CI) is like weighing the coin on a lab scale.',
    callout: 'Use the one-click Launch buttons below to jump straight into Live Lab with real scenarios loaded.',
  },
  {
    id: 'discoveries',
    num: '05',
    title: 'Our Real v6 & v7 Discoveries',
    subtitle: 'What the data actually showed (including honest surprises)',
    body: [
      '1. Goldilocks SNPH survives 9/9 literature calibration (v7-H4, n=40, 120 s): Fitting the model to all 9 published targets (loss 53.55 -> 0.016) still preserves the partial-anchoring peak. SNPH 0.22 reaches 20.29 mM ATP vs 18.49 mM at 0.02 (+1.79 mM, 95% CI [+0.13, +3.46], t=+2.18) and vs 3.24 mM at 0.82 (+17.05 mM, t=+23.84).',
      '2. Chronic senescence cliff in 9/9 calibration (Chase-4, n=10): Dual rescue beats Release at 300 s (19.72 vs 13.21 mM; +8.10 mM in v7-H4 n=15), then BOTH collapse to 0.00 by 480 s while Dual keeps tracks intact (0.936). Cause: fission/fusion at 0.0006 leaves mean mito health falling 0.178 -> 0.016, vs baseline Dual staying healthy (0.410, 26.21 mM at 600 s).',
      '3. Pulsed SNPH obeys Jensen inequality (v7-H5 & Chase-5, n=20-30, 600 s): Pulsed release (60 s period, duty 0.35-0.65) beats KO 0.02 (+3.34 to +4.82 mM), yet static 0.22 (16.06 mM) beats every pulse. Slow 120 s pulsing loses to its exact time-averaged static anchor across every duty (up to -3.76 mM, t=-3.39 at duty 0.35) and raises jams (0.67-0.72 vs 0.63-0.65).',
      '4. Unbuffered ROS tipping point & FF vs S vulnerability (v7-H1/H2/H3, Chase-1/2/3): With zero mitophagy, ROS runaway hits a razor-sharp cliff at ros_damage_leak = 0.020 (20x below 0.400 default), killing 100% of axons at >= 0.050 regardless of STMN2. Even during RIRR collapse, Slow (S) neurons live 1.88x longer than Fast-Fatigable (FF) (95.4 s vs 50.8 s median). With ROS off, S crushes FF by +12.70 mM at SNPH=0.22 (16.47 vs 3.76 mM, t=+18.31), Dual 0.22 beats STMN2-only at all rescue times (+5.15 to +11.70 mM), and coupled loops generate +3.21 to +5.61 mM excess ATP and -5.72 to -6.51 mM high-brake antagonism.',
      '5. Key primary literature: Kang et al. (Cell 2008, SNPH brake); Wang & Schwarz (Cell 2009, Miro1/Ca2+ arrest); Zhu & Sheng (JBC 2011, SNPH KO alone did not slow SOD1 ALS); Zorov et al. (Physiol Rev 2014, ROS-induced ROS release); Kaplan et al. (Neuron 2014, FF vulnerability); Lin et al. (Neuron 2017, stress-induced SNPH release); Klim & Melamed et al. (Nat Neurosci 2019) and Baughn et al. (Science 2023, TDP-43/STMN2).',
    ],
    analogy: 'Science works best when a surprise (like ROS killing even healthy axons, or static 0.22 beating pulsed drugs) exposes the exact missing biological ingredient, like mitophagy and organelle turnover.',
    callout: 'These are honest model observations from deterministic Go simulations, not clinical predictions. Every raw number is recorded in RESULTS.md.',
  },
];

const GLOSSARY = [
  { term: 'Motor neuron', key: 'axon_length', def: 'Nerve cell carrying move commands from spine to muscle.', analogy: 'A power plant connected to a distant factory by a long cable.' },
  { term: 'Soma', key: 'x = 0 um', def: 'The main cell body where organelles and RNA are made.', analogy: 'Home depot and recycling center at mile 0.' },
  { term: 'Axon', key: 'axon_length', def: 'The slender fiber carrying signals and cargo down to muscle.', analogy: 'A multi-lane highway stretched up to 1 meter long.' },
  { term: 'NMJ', key: 'nmj_demand', def: 'Neuromuscular junction: synapse where nerve activates muscle.', analogy: 'The power outlet plugged into the muscle.' },
  { term: 'ATP', key: 'distal_atp', def: 'Adenosine triphosphate, the universal energy molecule.', analogy: 'Rechargeable cash/fuel used for every cellular job.' },
  { term: 'Microtubule', key: 'lanes', def: 'Hollow structural tracks along the axon for cargo transport.', analogy: 'Railroad tracks laid in parallel lanes.' },
  { term: 'TDP-43', key: 'upstream ALS', def: 'Nuclear protein mislocalized in >97% of ALS; controls STMN2 splicing.', analogy: 'The factory supervisor whose absence garbles repair instructions.' },
  { term: 'STMN2', key: 'stmn2', def: 'Stathmin-2: maintains microtubule integrity and speeds repair.', analogy: 'The track repair crew fixing potholes.' },
  { term: 'Mitochondria', key: 'mito_count', def: 'Organelles that generate ATP and buffer calcium.', analogy: 'Mobile electric battery packs riding the cable.' },
  { term: 'Kinesin', key: 'v_anterograde', def: 'Motor protein moving cargo away from soma toward NMJ.', analogy: 'Eastbound cargo locomotive delivering batteries.' },
  { term: 'Dynein', key: 'v_retrograde', def: 'Motor protein carrying old cargo back to soma.', analogy: 'Westbound tow truck hauling spent batteries home.' },
  { term: 'SNPH', key: 'snph_anchor', def: 'Syntaphilin: anchors mitochondria stationary on microtubules.', analogy: 'The parking brake clamping a battery to the rail.' },
  { term: 'Miro1 / Ca2+', key: 'miro_ca_arrest', def: 'Calcium sensor that pauses kinesin at high synaptic activity.', analogy: 'Automatic brakes triggered near busy intersections.' },
  { term: 'ROS / RIRR', key: 'ros_damage_leak', def: 'Reactive oxygen species leaked by damaged mitochondria; self-amplifies.', analogy: 'Corrosive exhaust leaking onto neighboring engines.' },
  { term: 'PCr shuttle', key: 'pcr_shuttle', def: 'Phosphocreatine: fast-diffusing high-energy reserve buffer.', analogy: 'Express battery courier riding between power stations.' },
  { term: 'FF vs S neuron', key: 'preset', def: 'Fast-fatigable (vulnerable) vs Slow/oculomotor (resistant) subtypes.', analogy: 'Long-haul heavy truck vs nimble short-route courier.' },
  { term: 'Kymograph', key: '#kymo', def: 'Space-vs-time chart showing moving streaks vs stalled bars.', analogy: 'A time-lapse streak photo of highway traffic.' },
  { term: '95% CI / Paired t', key: 'discovery', def: 'Confidence interval comparing two treatments on identical random seeds.', analogy: 'Testing two tires on the exact same car and road.' },
];

const QUIZ = [
  { mod: 0, q: 'Why does the NMJ (far end) fail first in many ALS models?', opts: ['It is farthest from the soma and runs out of delivered ATP energy first.', 'Muscle cells eat the soma directly.', 'Axons only exist inside the brain.'], ans: 0, exp: 'Dying-back neuropathy starts at the energy-hungry NMJ when mitochondria fail to arrive down the long axon.' },
  { mod: 0, q: 'What threshold marks NMJ survival in this simulator?', opts: ['Distal ATP >= 1.50 mM AND NMJ health >= 0.50.', 'ROS >= 2.0 and Ca2+ >= 5.0.', 'Mitochondria count == 0.'], ans: 0, exp: 'Both the energy floor (1.50 ATP) and health gate (0.50) must hold for the NMJ to be scored as surviving.' },
  { mod: 1, q: 'What happens in ALS when TDP-43 leaves the nucleus?', opts: ['STMN2 splicing breaks, so microtubule repair drops and tracks fray.', 'SNPH disappears completely from all cells.', 'ATP starts diffusing 100x faster.'], ans: 0, exp: 'Loss of nuclear TDP-43 exposes a cryptic splice site in STMN2 RNA, depleting functional stathmin-2 protein.' },
  { mod: 1, q: 'Which analogy best describes syntaphilin (SNPH)?', opts: ['A parking brake that locks mitochondria onto the rail.', 'A fuel tank storing glucose in the muscle.', 'An antibody attacking viruses.'], ans: 0, exp: 'SNPH tethers mitochondria to microtubules, creating the stationary pool (Kang et al., Cell 2008).' },
  { mod: 2, q: 'What causes the "Zombie Mitochondria" ROS cascade in v7?', opts: ['Damaged mitochondria leak ROS that damages neighbors, amplifying further without mitophagy.', 'Healthy kinesin motors produce too much oxygen.', 'Microtubules melt whenever ATP exceeds 20 mM.'], ans: 0, exp: 'ROS-induced ROS release (Zorov et al., Physiol Rev 2014) creates a positive feedback loop when clearance/mitophagy is absent.' },
  { mod: 2, q: 'Why are FF motor neurons more vulnerable than S/oculomotor neurons?', opts: ['Longer axons, higher firing/NMJ demand, and weaker Ca2+ buffering.', 'FF neurons lack any mitochondria at birth.', 'S neurons have zero STMN2.'], ans: 0, exp: 'Length, metabolic demand, and lower calcium buffering converge to push FF units past their ATP margin first.' },
  { mod: 3, q: 'On a kymograph (x = position, y = time downward), what is a diagonal line heading down-right?', opts: ['A mitochondrion moving anterograde toward the NMJ.', 'A permanently broken microtubule lane.', 'A mitochondrion locked motionless by SNPH.'], ans: 0, exp: 'Changing position as time moves down creates a diagonal streak; vertical bars mean the organelle is stationary or jammed.' },
  { mod: 3, q: 'Why does Twin Axons run Universe A and B on the same random seed?', opts: ['To pair out random luck so differences reflect only the treatment.', 'To double the frame rate of the browser.', 'Because ChaCha8 only accepts one seed globally.'], ans: 0, exp: 'Common random numbers sharply tighten confidence intervals when comparing two interventions.' },
  { mod: 4, q: 'Did the partial-SNPH "Goldilocks" peak survive 9/9 literature calibration?', opts: ['Yes: at 120 s (n=40), SNPH 0.22 beat both 0.02 (+1.79 mM) and 0.82 (+17.05 mM).', 'No: it vanished completely under 9/9 calibration.', 'It only appeared when STMN2 was set to 0.00.'], ans: 0, exp: 'Under v7-calibrated-9of9, 0.12-0.22 formed a clear interior peak above both KO (0.02) and high brake (0.82).' },
  { mod: 4, q: 'In v7-H5 (600 s, n=30), how did pulsed SNPH compare with static partial SNPH 0.22?', opts: ['Pulsed beat KO (0.02) strongly, yet LOST to static partial 0.22 (16.06 mM).', 'Pulsed beat static 0.22 by +12 mM.', 'Pulsed and KO were identical to three decimals.'], ans: 0, exp: 'Alternating ON/OFF bursts raised true jams (0.68 to 0.73 vs 0.63) and underperformed continuous partial braking (0.22).' },
];

const LIVE_DEMOS = [
  { label: 'Healthy baseline', desc: 'Load balanced baseline tracks and inspect normal traffic.', preset: 'baseline' },
  { label: 'ALS-like crash', desc: 'Low STMN2 + locked SNPH brake (0.95). Watch NMJ ATP drop.', preset: 'stmn2-loss-snph-brake' },
  { label: 'Goldilocks 0.22', desc: 'Load partial SNPH (0.22) balancing mobility and retention.', preset: 'v7-goldilocks-022' },
  { label: 'Open Twin Axons', desc: 'Compare SNPH release vs Dual rescue on identical seed 7.', twin: true },
  { label: 'Inspect Microscope', desc: 'Jump to Live Lab and open the 200 um organelle microscope.', micro: true },
];

let activeMod = 0;
let selectedPart = 'axon';
let quizChoice = new Map();
let glossaryQuery = '';
let toy = { stmn2: 0.7, snph: 0.3, ros: 0.05 };
let toyRaf = null;
let toyEntities = [];
let toyKymoRows = [];
let toyTick = 0;

function resetToy() {
  toyEntities = [];
  for (let i = 0; i < 24; i++) {
    toyEntities.push({
      x: (i / 24) * 0.92 + 0.04,
      lane: i % 4,
      dir: i % 3 === 0 ? -1 : 1,
      health: 0.95,
      docked: false,
      jammed: false,
    });
  }
  toyKymoRows = [];
  toyTick = 0;
}

function stepToy() {
  toyTick++;
  const breakProb = Math.max(0.01, (1 - toy.stmn2) * 0.12 + toy.ros * 0.16);
  const repairProb = toy.stmn2 * 0.06;
  for (const e of toyEntities) {
    if (e.docked) {
      if (Math.random() < (1 - toy.snph) * 0.05 + 0.004) e.docked = false;
    } else if (Math.random() < toy.snph * 0.035) {
      e.docked = true;
    }
    if (e.jammed) {
      if (Math.random() < repairProb) e.jammed = false;
    } else if (!e.docked && e.x > 0.25 && e.x < 0.75 && Math.random() < breakProb * 0.15) {
      e.jammed = true;
    }
    if (toy.ros > 0.05 && Math.random() < toy.ros * 0.02) {
      e.health = Math.max(0.15, e.health - 0.02);
    } else if (e.x < 0.08) {
      e.health = 1.0;
    }
    if (!e.docked && !e.jammed) {
      e.x += e.dir * (0.003 + 0.003 * toy.stmn2);
      if (e.x > 0.95) { e.x = 0.95; e.dir = -1; }
      if (e.x < 0.05) { e.x = 0.05; e.dir = 1; }
    }
  }
  if (toyTick % 2 === 0) {
    const row = toyEntities.map((e) => ({ x: e.x, c: e.jammed ? 'jam' : (e.docked ? 'dock' : (e.dir > 0 ? 'ant' : 'ret')) }));
    toyKymoRows.push(row);
    if (toyKymoRows.length > 52) toyKymoRows.shift();
  }
}

function drawToyCanvas() {
  const cv = $('academy-canvas');
  if (!cv) return;
  const pal = canvasPalette();
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  const W = cv.width;
  const H = cv.height;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, W, H);

  // Top half: animated axon lanes; bottom half: live scrolling kymograph.
  const laneTop = 26;
  const laneH = 92;
  const x0 = 56;
  const gw = W - 112;

  if (toy.ros > 0.05) {
    ctx.fillStyle = 'rgba(220, 38, 38, ' + Math.min(0.32, toy.ros * 0.35).toFixed(2) + ')';
    ctx.fillRect(x0, laneTop, gw, laneH);
  }

  // Soma and NMJ blocks.
  ctx.fillStyle = pal.light ? '#cbd5e1' : '#1e293b';
  ctx.fillRect(8, laneTop, 42, laneH);
  ctx.fillRect(x0 + gw + 6, laneTop, 42, laneH);
  ctx.fillStyle = pal.text;
  ctx.font = '12px ui-monospace, monospace';
  ctx.textAlign = 'center';
  ctx.fillText('Soma', 29, laneTop + laneH / 2 + 4);
  ctx.fillText('NMJ', x0 + gw + 27, laneTop + laneH / 2 + 4);

  // Microtubule lanes.
  for (let l = 0; l < 4; l++) {
    const cy = laneTop + (l + 0.5) * (laneH / 4);
    ctx.strokeStyle = toy.stmn2 < 0.35 ? '#e69f00' : (pal.light ? '#64748b' : '#475569');
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(x0, cy);
    ctx.lineTo(x0 + gw, cy);
    ctx.stroke();
  }

  // Mitochondria.
  let distalHealthy = 0;
  for (const e of toyEntities) {
    const px = x0 + e.x * gw;
    const py = laneTop + (e.lane + 0.5) * (laneH / 4);
    if (e.x > 0.7) distalHealthy += e.health;
    ctx.fillStyle = e.jammed ? '#ff5a3c' : (e.docked ? '#e69f00' : (e.dir > 0 ? '#46c99a' : '#56b4e9'));
    ctx.beginPath();
    ctx.roundRect(px - 7, py - 4, 14, 8, 4);
    ctx.fill();
  }

  // Labels & toy distal ATP indicator.
  const estATP = Math.max(0, Math.min(28, distalHealthy * 4.2 + toy.stmn2 * 3 - toy.ros * 14));
  ctx.fillStyle = pal.muted;
  ctx.textAlign = 'left';
  ctx.fillText('Axon lanes (green=to NMJ, blue=to Soma, amber=SNPH parked, red=jammed)', x0, 17);
  ctx.textAlign = 'right';
  ctx.fillStyle = estATP >= 1.5 ? '#46c99a' : '#ff5a3c';
  ctx.fillText('Toy NMJ ATP: ' + estATP.toFixed(1) + ' mM', W - 12, 17);

  // Kymograph section.
  const kTop = 138;
  const kH = H - kTop - 10;
  ctx.fillStyle = pal.muted;
  ctx.textAlign = 'left';
  ctx.fillText('Live Kymograph (diagonal = moving, vertical = parked/jammed)', x0, kTop - 5);
  ctx.strokeStyle = pal.axis;
  ctx.strokeRect(x0, kTop, gw, kH);
  for (let r = 0; r < toyKymoRows.length; r++) {
    const ry = kTop + (r / 52) * kH;
    for (const p of toyKymoRows[r]) {
      ctx.fillStyle = p.c === 'jam' ? '#ff5a3c' : (p.c === 'dock' ? '#e69f00' : (p.c === 'ant' ? '#46c99a' : '#56b4e9'));
      ctx.fillRect(x0 + p.x * gw - 1.5, ry, 3, 2);
    }
  }
}

function startToyLoop() {
  if (toyRaf) return;
  const frame = () => {
    const root = $('academy-root');
    if (root && !root.hidden && state.tab === 'guide' && state.guide === 'academy') {
      stepToy();
      drawToyCanvas();
    }
    toyRaf = requestAnimationFrame(frame);
  };
  toyRaf = requestAnimationFrame(frame);
}

async function launchLiveDemo(d) {
  try {
    if (d.twin) {
      hooks.selectTab('live');
      const tp = $('twin-panel');
      if (tp) tp.hidden = false;
      const view = await postJSON('/api/twin/start', {
        preset_a: 'stmn2-loss-snph-release',
        preset_b: 'dual-rescue',
        seed: 7,
        speed: 8,
      });
      hooks.applyTwinState(view);
      setStatus('live-state', 'Academy launched Twin Axons: Release vs Dual rescue (seed 7).', 'ok');
      return;
    }
    if (d.micro) {
      hooks.selectTab('live');
      const mp = $('microscope-panel');
      if (mp) mp.open = true;
      hooks.refreshMicroscope(true);
      setStatus('live-state', 'Academy opened Zoomable Microscope. Click any mitochondrion to inspect.', 'ok');
      return;
    }
    const res = await postJSON('/api/presets/' + encodeURIComponent(d.preset), {});
    if (res.values) state.values = res.values;
    if (res.status) hooks.applyStatus(res.status);
    hooks.syncQuickControls();
    hooks.renderCalibration();
    hooks.selectTab('live');
    setStatus('live-state', 'Academy loaded preset: ' + d.label + '.', 'ok');
  } catch (e) {
    setStatus('academy-status', 'Could not launch live demo: ' + (e.message || e), 'error');
  }
}

function quizScore() {
  let right = 0;
  QUIZ.forEach((q, i) => {
    if (quizChoice.get(i) === q.ans) right++;
  });
  return right;
}

function renderAcademy() {
  const root = $('academy-root');
  if (!root) return;
  root.textContent = '';

  const shell = document.createElement('div');
  shell.className = 'academy-shell';

  // Header & mastery bar.
  const hero = document.createElement('div');
  hero.className = 'panel academy-hero';
  const heroText = document.createElement('div');
  const h2 = document.createElement('h2');
  h2.textContent = 'Zero-to-Hero ALS & Simulator Academy';
  const hp = document.createElement('p');
  hp.className = 'hint';
  hp.textContent = 'No biology background needed. Five short lessons, an interactive axon sandbox, one-click Live Lab launches, a 10-question quiz, and an 18-term glossary.';
  heroText.append(h2, hp);

  const scoreBox = document.createElement('div');
  scoreBox.className = 'academy-score-box';
  const score = quizScore();
  const prog = document.createElement('progress');
  prog.max = QUIZ.length;
  prog.value = score;
  prog.setAttribute('aria-label', 'Quiz mastery score');
  const scoreLabel = document.createElement('span');
  scoreLabel.className = 'mono hint';
  scoreLabel.id = 'academy-score';
  scoreLabel.textContent = score + '/' + QUIZ.length + ' quiz';
  scoreBox.append(prog, scoreLabel);
  hero.append(heroText, scoreBox);
  shell.appendChild(hero);

  const statusP = document.createElement('p');
  statusP.className = 'status-line';
  statusP.id = 'academy-status';
  statusP.setAttribute('aria-live', 'polite');
  shell.appendChild(statusP);

  // Module stepper.
  const steps = document.createElement('div');
  steps.className = 'academy-steps';
  MODULES.forEach((m, i) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'academy-step' + (i === activeMod ? ' is-active' : '');
    btn.dataset.academyMod = String(i);
    const modQs = QUIZ.map((q, qi) => ({ q, qi })).filter((x) => x.q.mod === i);
    const modDone = modQs.every((x) => quizChoice.get(x.qi) === x.q.ans);
    if (modDone) btn.classList.add('is-done');
    const sn = document.createElement('span');
    sn.className = 'academy-step-num';
    sn.textContent = 'MODULE ' + m.num + (modDone ? ' (done)' : '');
    const st = document.createElement('span');
    st.textContent = m.title;
    btn.append(sn, st);
    btn.addEventListener('click', () => {
      activeMod = i;
      renderAcademy();
    });
    steps.appendChild(btn);
  });
  shell.appendChild(steps);

  // Active lesson panel.
  const mod = MODULES[activeMod];
  const lesson = document.createElement('div');
  lesson.className = 'panel academy-lesson';
  const lh = document.createElement('h3');
  lh.textContent = mod.num + '. ' + mod.title;
  const lsub = document.createElement('p');
  lsub.className = 'hint';
  lsub.textContent = mod.subtitle;
  lesson.append(lh, lsub);
  mod.body.forEach((para) => {
    const p = document.createElement('p');
    p.textContent = para;
    lesson.appendChild(p);
  });
  const ana = document.createElement('div');
  ana.className = 'academy-analogy';
  ana.textContent = 'Analogy: ' + mod.analogy;
  const cal = document.createElement('div');
  cal.className = 'academy-callout';
  cal.textContent = mod.callout;
  lesson.append(ana, cal);

  // Interactive Live Lab launch buttons in Module 4.
  if (activeMod === 3) {
    const lg = document.createElement('div');
    lg.className = 'academy-live-grid';
    LIVE_DEMOS.forEach((d) => {
      const card = document.createElement('div');
      card.className = 'academy-live-card';
      const t = document.createElement('strong');
      t.textContent = d.label;
      const p = document.createElement('span');
      p.className = 'hint';
      p.textContent = d.desc;
      const b = document.createElement('button');
      b.type = 'button';
      b.className = 'btn btn-compact primary';
      b.textContent = 'Try it live';
      b.addEventListener('click', () => launchLiveDemo(d));
      card.append(t, p, b);
      lg.appendChild(card);
    });
    lesson.appendChild(lg);
  }

  // Prev / Next nav.
  const nav = document.createElement('div');
  nav.className = 'academy-nav';
  const prev = document.createElement('button');
  prev.type = 'button';
  prev.className = 'btn btn-compact';
  prev.textContent = 'Previous module';
  prev.disabled = activeMod === 0;
  prev.addEventListener('click', () => { activeMod = Math.max(0, activeMod - 1); renderAcademy(); });
  const next = document.createElement('button');
  next.type = 'button';
  next.className = 'btn btn-compact primary';
  next.textContent = activeMod === MODULES.length - 1 ? 'Jump to Glossary' : 'Next module';
  next.addEventListener('click', () => {
    if (activeMod < MODULES.length - 1) { activeMod++; renderAcademy(); }
    else { const g = $('academy-glossary'); if (g) g.scrollIntoView({ behavior: 'smooth' }); }
  });
  nav.append(prev, next);
  lesson.appendChild(nav);
  shell.appendChild(lesson);

  // Interactive Axon & Kymograph Sandbox.
  const sand = document.createElement('div');
  sand.className = 'panel';
  const sh = document.createElement('div');
  sh.className = 'panel-head';
  const shTitle = document.createElement('h3');
  shTitle.textContent = 'Interactive Mini-Axon & Kymograph Sandbox';
  const rst = document.createElement('button');
  rst.type = 'button';
  rst.className = 'btn btn-compact';
  rst.textContent = 'Reset sandbox';
  rst.addEventListener('click', () => { resetToy(); drawToyCanvas(); });
  sh.append(shTitle, rst);
  sand.appendChild(sh);

  const controls = document.createElement('div');
  controls.className = 'academy-toy-controls';
  [
    ['stmn2', 'STMN2 (track repair)', 0, 1, 0.05],
    ['snph', 'SNPH (parking brake)', 0, 1, 0.05],
    ['ros', 'ROS leak (exhaust)', 0, 0.5, 0.02],
  ].forEach(([k, label, min, max, step]) => {
    const lbl = document.createElement('label');
    const sp = document.createElement('span');
    sp.className = 'mono';
    sp.textContent = label + ': ' + toy[k].toFixed(2);
    const inp = document.createElement('input');
    inp.type = 'range';
    inp.min = String(min);
    inp.max = String(max);
    inp.step = String(step);
    inp.value = String(toy[k]);
    inp.addEventListener('input', () => {
      toy[k] = Number(inp.value);
      sp.textContent = label + ': ' + toy[k].toFixed(2);
    });
    lbl.append(sp, inp);
    controls.appendChild(lbl);
  });
  sand.appendChild(controls);

  const cv = document.createElement('canvas');
  cv.id = 'academy-canvas';
  cv.className = 'academy-canvas';
  cv.width = 920;
  cv.height = 240;
  cv.setAttribute('aria-label', 'Interactive mini-axon animation and live kymograph');
  sand.appendChild(cv);

  const parts = document.createElement('div');
  parts.className = 'academy-part-row';
  const partOut = document.createElement('p');
  partOut.className = 'hint';
  partOut.id = 'academy-part-info';
  partOut.textContent = PART_INFO[selectedPart];
  Object.keys(PART_INFO).forEach((k) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'chip chip-compact';
    b.setAttribute('aria-pressed', k === selectedPart ? 'true' : 'false');
    b.textContent = k.toUpperCase();
    b.addEventListener('click', () => {
      selectedPart = k;
      partOut.textContent = PART_INFO[k];
      parts.querySelectorAll('button').forEach((x) => x.setAttribute('aria-pressed', x === b ? 'true' : 'false'));
    });
    parts.appendChild(b);
  });
  sand.append(parts, partOut);
  shell.appendChild(sand);

  // Quiz section (shows active module questions + toggle to show all 10).
  const qPanel = document.createElement('div');
  qPanel.className = 'panel';
  const qh = document.createElement('div');
  qh.className = 'panel-head';
  const qt = document.createElement('h3');
  qt.textContent = 'Check Your Understanding (10-Question Quiz)';
  const qReset = document.createElement('button');
  qReset.type = 'button';
  qReset.className = 'btn btn-compact';
  qReset.textContent = 'Retry quiz';
  qReset.addEventListener('click', () => { quizChoice.clear(); renderAcademy(); });
  qh.append(qt, qReset);
  qPanel.appendChild(qh);

  QUIZ.forEach((item, qi) => {
    const wrap = document.createElement('div');
    wrap.className = 'academy-quiz-item';
    const qText = document.createElement('p');
    qText.className = 'academy-quiz-q';
    qText.textContent = 'Q' + (qi + 1) + ' (Mod ' + (item.mod + 1) + '): ' + item.q;
    const opts = document.createElement('div');
    opts.className = 'academy-quiz-opts';
    const picked = quizChoice.get(qi);
    item.opts.forEach((opt, oi) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.className = 'academy-opt';
      if (picked != null) {
        b.disabled = true;
        if (oi === item.ans) b.classList.add('is-correct');
        else if (oi === picked) b.classList.add('is-wrong');
      }
      b.textContent = opt;
      b.addEventListener('click', () => {
        quizChoice.set(qi, oi);
        renderAcademy();
      });
      opts.appendChild(b);
    });
    wrap.append(qText, opts);
    if (picked != null) {
      const ex = document.createElement('p');
      ex.className = 'academy-explain';
      ex.textContent = (picked === item.ans ? 'Correct. ' : 'Not quite. ') + item.exp;
      wrap.appendChild(ex);
    }
    qPanel.appendChild(wrap);
  });
  shell.appendChild(qPanel);

  // Searchable 18-term glossary.
  const gPanel = document.createElement('div');
  gPanel.className = 'panel';
  gPanel.id = 'academy-glossary';
  const gh = document.createElement('div');
  gh.className = 'panel-head';
  const gt = document.createElement('h3');
  gt.textContent = 'Plain-English Glossary (18 terms)';
  const gInput = document.createElement('input');
  gInput.type = 'search';
  gInput.id = 'academy-glossary-search';
  gInput.placeholder = 'Filter terms (e.g. SNPH, ATP, ROS)';
  gInput.setAttribute('aria-label', 'Filter glossary terms');
  gInput.value = glossaryQuery;
  gh.append(gt, gInput);
  gPanel.appendChild(gh);

  const gGrid = document.createElement('div');
  gGrid.className = 'academy-glossary-grid';
  const fillGlossary = () => {
    gGrid.textContent = '';
    const q = glossaryQuery.trim().toLowerCase();
    const rows = GLOSSARY.filter((x) => !q || (x.term + ' ' + x.key + ' ' + x.def + ' ' + x.analogy).toLowerCase().includes(q));
    if (rows.length === 0) {
      const p = document.createElement('p');
      p.className = 'hint';
      p.textContent = 'No matching terms.';
      gGrid.appendChild(p);
      return;
    }
    rows.forEach((x) => {
      const card = document.createElement('div');
      card.className = 'academy-term';
      const st = document.createElement('strong');
      st.textContent = x.term;
      const ky = document.createElement('div');
      ky.className = 'mono';
      ky.textContent = x.key;
      const df = document.createElement('div');
      df.textContent = x.def;
      const an = document.createElement('div');
      an.className = 'hint';
      an.textContent = 'Analogy: ' + x.analogy;
      card.append(st, ky, df, an);
      gGrid.appendChild(card);
    });
  };
  gInput.addEventListener('input', () => {
    glossaryQuery = gInput.value;
    fillGlossary();
  });
  fillGlossary();
  gPanel.appendChild(gGrid);
  shell.appendChild(gPanel);

  root.appendChild(shell);
  drawToyCanvas();
}

export function initAcademy() {
  resetToy();
  renderAcademy();
  startToyLoop();
  const themeBtn = $('btn-theme');
  if (themeBtn) {
    themeBtn.addEventListener('click', () => setTimeout(drawToyCanvas, 20));
  }
}

export function openAcademy() {
  hooks.selectTab('guide');
  if (hooks.applyGuideGroup) hooks.applyGuideGroup('academy');
  drawToyCanvas();
}

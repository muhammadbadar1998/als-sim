import { $, hooks, postJSON, setStatus, state } from './state.js';
import { canvasPalette } from './theme.js';

const PART_INFO = {
  soma: 'Soma (cell body, x = 0 um): control room in the spine that makes new mitochondria and recycles old ones.',
  axon: 'Axon (0 to 2000+ um): a microscopic cable lined with parallel microtubule lanes stretching up to 1 meter in humans.',
  nmj: 'NMJ (Neuromuscular Junction, x = L): plug connecting the nerve to muscle. Survives if distal ATP >= 1.50 mM AND NMJ health >= 0.50.',
  mito: 'Mitochondria: mobile rechargeable batteries generating ATP and soaking up calcium. Sick ones leak ROS until cleared by mitophagy.',
  stmn2: 'STMN2 (Stathmin-2): track maintenance crew. TDP-43 controls its RNA splicing; when STMN2 drops, rails fray and fail to heal.',
  snph: 'SNPH (Syntaphilin): parking brake clamping mitochondria to rails. Partial braking (~0.22) balances delivery and distal retention.',
  mitoqc: 'Mitophagy (PINK1/Parkin): on-site recycling crew that removes worn-out mitochondria before they trigger a ROS chain reaction.',
};

const CAUSAL_NODES = [
  { id: 'tdp', label: 'TDP-43 / STMN2', x: 75, y: 55, desc: 'Nuclear TDP-43 keeps STMN2 spliced cleanly. Losing TDP-43 drains STMN2, cutting microtubule repair and raising breakage.' },
  { id: 'tracks', label: 'Tracks', x: 255, y: 55, desc: 'Parallel microtubule lanes carry kinesin/dynein traffic. Broken rails stall mitochondria and trigger jams unless repaired or bypassed.' },
  { id: 'snph', label: 'SNPH Brake', x: 75, y: 165, desc: 'Syntaphilin locks mitochondria stationary. Moderate braking (~0.22) keeps batteries docked at demand sites; excessive braking (0.95) traps them mid-axon.' },
  { id: 'mito', label: 'Mitochondria', x: 255, y: 165, desc: 'Healthier mitochondria make more ATP and buffer more Ca2+. Asymmetric fission splits off damaged halves for recycling.' },
  { id: 'ros', label: 'ROS Exhaust', x: 445, y: 55, desc: 'Damaged mitochondria leak reactive oxygen species (ROS). Without mitophagy, ROS oxidizes neighbors and tracks (RIRR runaway).' },
  { id: 'mitoqc', label: 'Mitophagy', x: 445, y: 165, desc: 'Clears depolarized mitochondria (health < recycle_threshold). Stops ROS runaway and keeps distal population healthy over 300-900 s.' },
  { id: 'ca', label: 'Ca2+ / Miro1', x: 625, y: 55, desc: 'Muscle firing floods the NMJ with calcium. Healthy mitochondria buffer Ca2+, and Miro1 pauses kinesin where energy demand peaks.' },
  { id: 'nmj', label: 'ATP & NMJ', x: 625, y: 165, desc: 'Distal ATP powers the synapse (survival >= 1.50 mM, health >= 0.50). Prolonged starvation shrinks the NMJ backward irreversibly.' },
];

const CAUSAL_EDGES = [
  ['tdp', 'tracks', 'repairs / prevents breaks'],
  ['tracks', 'mito', 'carries motors'],
  ['snph', 'mito', 'anchors on rail'],
  ['mito', 'nmj', 'delivers ATP'],
  ['mito', 'ros', 'damaged leak'],
  ['ros', 'tracks', 'oxidizes rails'],
  ['ros', 'mito', 'bystander damage'],
  ['mitoqc', 'mito', 'clears sick ones'],
  ['mitoqc', 'ros', 'breaks RIRR loop'],
  ['nmj', 'ca', 'firing influx'],
  ['ca', 'mito', 'Miro1 arrest / buffer'],
  ['nmj', 'tracks', 'ATP funds repair'],
];

const TIMELINE = [
  { ver: 'v1-v3', title: 'Toy Engine & Dashboard', text: 'Pure-Go Struct-of-Arrays axon corridor, ChaCha8 seeded RNG, live kymograph, and initial STMN2 x SNPH hypothesis.' },
  { ver: 'v4-v5', title: 'Stationary Pool & Evidence Classes', text: 'Mid-axon SNPH docking discovered (H5 dominant mechanism); every parameter tagged with literature_range vs model_proxy.' },
  { ver: 'v6', title: 'Crank-Nicolson PDEs & Spatial Hash', text: 'Implicit stable ATP/PCr/lactate/stress diffusion, reversible CK buffer, lateral lane switching, O(N) fission/fusion.' },
  { ver: 'v7', title: 'Microscope, Discovery & Falsification', text: '60fps offscreen kymograph, zoomable 100-400 um Microscope, Twin Axons, Laser Sever, 1D/2D Discovery + KM + Bliss. Caught unbuffered ROS cliff and falsified slow pulsed SNPH.' },
  { ver: 'v8', title: 'Mitophagy, 10/10 Rigor & Masterclass', text: 'Added axonal mitophagy, health-conserving asymmetric fission, 4 anchors + 6 emergent (10/10), Holm/BCa contrasts in Discovery, dt convergence, and this 8-chapter Masterclass.' },
];

const CHAPTERS = [
  {
    id: 'biozero', num: '01', title: 'Cell Biology from Zero',
    sub: 'DNA to RNA to TDP-43 to the 1-meter power cable',
    body: [
      'Every living cell runs on instructions written in DNA (the master blueprint). To build a tool, the cell copies one page of DNA into RNA (a working draft), trims out filler sections (splicing), and reads it to build a protein (the actual machine).',
      'In a motor neuron, a nuclear protein called TDP-43 acts like an editor trimming RNA drafts properly. In over 97% of ALS cases, TDP-43 slips out of the nucleus into the outer jelly (cytoplasm). Without the editor, the RNA draft for STMN2 gets cut short and becomes useless.',
      'Why does that break a muscle? Because a motor neuron has an outrageous shape: its cell body (soma) lives in your spine, while its cable (axon) can stretch 1 meter down to your foot. The plug where it meets muscle is the neuromuscular junction (NMJ).',
      'Everything at that plug runs on ATP (cellular electricity/currency). When fuel stops arriving at the far end, the NMJ unplugs and shrinks backward long before the cell body dies (dying-back neuropathy).',
    ],
    analogy: 'Imagine a city power plant (soma) linked to a distant ski resort (NMJ) by a 1-mile rail line. If the HQ editor forgets to print track-repair manuals (STMN2), the resort loses power long before HQ collapses.',
    callout: 'Survival rule in this simulator: the NMJ survives when Distal ATP >= 1.50 mM AND NMJ health >= 0.50.',
  },
  {
    id: 'supply', num: '02', title: 'The Axonal Supply Chain',
    sub: 'Tracks, batteries, two-way motors, and the parking brake',
    body: [
      'Microtubules are parallel railway lanes running from soma to NMJ (8 lanes by default; 4 in the 10/10 calibrated preset to match published per-lane density). STMN2 slows track breakdown and speeds repair.',
      'Mitochondria are mobile rechargeable battery packs that produce ATP as they travel. Kinesin motors walk outward to the NMJ (anterograde), while dynein motors tow worn-out mitochondria back to the soma (retrograde) for recycling.',
      'If a lane snaps, mitochondria can try lateral lane switching onto a neighboring intact lane. If neighbors are blocked or broken too, organelles pile up into a true traffic jam.',
      'SNPH (syntaphilin) is the parking brake that clamps mitochondria onto the rail where local energy is needed (Kang et al., Cell 2008). Too tight (0.95) locks batteries mid-axon; too loose (0.02) fails to retain enough at the NMJ. Partial braking (~0.22) balances both.',
      'Two backup energy loops sit in the code: the phosphocreatine (PCr) shuttle (fast-diffusing reserve battery) and local glycolysis (emergency backup generator that emits lactate).',
    ],
    analogy: 'Electric delivery vans (mitochondria) on a multi-lane highway. Kinesin drives east, dynein drives west, STMN2 patches potholes, lane switching goes around cones, and SNPH is the emergency parking brake.',
    callout: 'Try dragging SNPH up to 0.90 in the sandbox below: diagonal traffic streaks instantly freeze into vertical parked bars.',
  },
  {
    id: 'loops', num: '03', title: 'Coupled Feedback Loops',
    sub: 'Click any node below to trace real ALS feedback chains',
    body: [
      'Real neurons are webs of feedback loops, not one-way pipes. v7 and v8 connect five critical loops you can toggle on and inspect:',
      '1. Synaptic Ca2+ & Miro1 arrest (Wang & Schwarz, Cell 2009): Heavy firing floods the NMJ with calcium. Healthy mitochondria soak it up, and Miro1 pauses kinesin so fuel stops where demand spikes. Excess Ca2+ oxidizes rails.',
      '2. ROS-induced ROS release (Zorov et al., Physiol Rev 2014): Sick mitochondria leak toxic exhaust (ROS) that damages nearby batteries and rails, creating a self-amplifying zombie cascade.',
      '3. Axonal mitophagy & asymmetric fission (Twig et al., EMBO J 2008; Ashrafi et al., JCB 2014; Evans & Holzbaur, JCB 2020): v8 splits damaged organelles asymmetrically (keeping one healthy daughter and isolating damage in the other) and removes depolarized units locally before ROS runs away.',
      '4. ATP-coupled repair & Michaelis-Menten motors: Patching tracks and driving motors both require ATP, so low energy slows its own rescue.',
      '5. Irreversible NMJ retraction & FF vs S vulnerability: Starved terminals shrink physically. Fast-fatigable (FF) neurons (long, high-firing, high-demand) fail far sooner than slow/oculomotor (S) neurons.',
    ],
    analogy: 'Without a tow truck and scrapyard (mitophagy), one leaking junker rusts the entire highway. With mitophagy on, damaged vans get pulled off-road before triggering a pile-up.',
    callout: 'Click any box inside the interactive causal loop diagram below to highlight its exact incoming and outgoing effects.',
  },
  {
    id: 'history', num: '04', title: 'How ALS Axon Lab Evolved',
    sub: 'From first prototype to v8 scientific rigor',
    body: [
      'You do not have to read 40 pull requests to catch up. Every major upgrade answered a concrete flaw caught by testing, calibration, or falsification:',
      'Whenever an experiment broke an expectation (for example unbuffered ROS killing healthy axons in v7, or the 9/9 calibrated preset hitting a senescence cliff at 480 s), we left the old failed result on record in RESULTS.md and upgraded the biophysics in the next version rather than hiding it.',
    ],
    analogy: 'Like crash-testing a car from v1 to v8: you keep every crash video on file so you know exactly why the airbag (mitophagy) and crumple zone (10/10 emergent validation) were added.',
    callout: 'Review the v1 to v8 cards below to see what each version added and why.',
  },
  {
    id: 'math', num: '05', title: 'How the Math & Code Work',
    sub: 'Plain-English tour of the pure-Go engine',
    body: [
      'Struct-of-Arrays (SoA) for speed: Instead of allocating one heap object per mitochondrion, the engine stores parallel flat arrays (X[], Lane[], Health[], SNPH[], Size[]). That delivers 0 B/op and 0 allocs/tick at both 800 and 5000 mitochondria.',
      'Fixed timestep (dt = 0.01 s): Every tick advances simulated time by 1/100th of a second regardless of how fast your CPU runs. Wall-clock speed only controls how many ticks play per second. TestTimestepConvergence checks dt = 0.005, 0.010, and 0.020 s.',
      'Crank-Nicolson PDE diffusion: ATP, PCr, stress, ROS, and Ca2+ diffuse along 5 um bins using an unconditionally stable tridiagonal matrix solver so concentrations never explode numerically.',
      'ChaCha8 deterministic RNG: Every random coin flip (catastrophe, docking, fission, mitophagy) comes from a seeded cryptographic stream. Same config + same seed always produces the exact same SHA-style state signature.',
    ],
    analogy: 'Like a chess replay file: if two scientists start from the exact same board and seed, every single move over 90,000 ticks matches bit-for-bit.',
    callout: 'Purity rule: internal/engine and internal/bio import zero net/http and zero dashboard code.',
  },
  {
    id: 'rigor', num: '06', title: 'Scientific Rigor & Statistics Bootcamp',
    sub: 'How to read claims and spot weak science immediately',
    body: [
      '1. Common Random Numbers (paired CRN): Comparing Universe A and B on the exact same seeds cancels out lucky starting layouts, shrinking error bars dramatically.',
      '2. 95% CI & BCa Bootstrap: A confidence interval estimates where the true mean difference sits. If it crosses zero, the effect is unresolved at that sample size. BCa handles skewed data cleanly.',
      '3. Holm-Bonferroni correction: If you run 20 tests at p < 0.05, you get ~1 false alarm by pure luck. Discovery Workbench automatically applies Holm adjustment to every pairwise contrast table.',
      '4. Anchor vs Emergent validation (v8 10/10): Setting ATP diffusion to 86 um^2/s directly is an INPUT ANCHOR (not a prediction!). Healthy motile fraction, velocity, fission/fusion rate, STMN2 recovery, and 300 s homeostasis are EMERGENT outcomes.',
      '5. Pre-registration & Falsification: Every hypothesis (v7-H1..H5, v8-H1..H3) is locked into HYPOTHESES.md BEFORE running the simulations. When slow pulsed SNPH failed to beat static 0.22, we recorded it honestly as falsified.',
      '6. Time-to-event (Kaplan-Meier) & Bliss Synergy: KM tracks exact median survival time before collapse; Bliss checks if combining STMN2 + SNPH beats the sum of each alone.',
    ],
    analogy: 'Checking 10/10 without separating anchors from emergent outcomes is like grading yourself on questions where you already wrote down the answer key.',
    callout: 'Every parameter in Parameters & Calibration carries an evidence badge (literature_range, reference_informed, model_proxy, output_unit, or configuration_range).',
  },
  {
    id: 'missions', num: '07', title: 'Predict, Run & Explain Missions',
    sub: 'Lock in a prediction first, then test it on the live Go engine',
    body: [
      'Active prediction beats passive reading. For each mission below, pick what you think will happen, then click Launch to jump directly into Live Lab, Twin Axons, the Microscope, or Auto-Calibrate 10/10.',
    ],
    analogy: 'Real scientists state a prediction before looking at the screen so hindsight bias cannot fool them.',
    callout: 'Finish a mission prediction to reveal the mechanism explanation and unlock the live launch button.',
  },
  {
    id: 'mastery', num: '08', title: 'Flashcards, Exam & Glossary',
    sub: '12 flippable flashcards, 16-question exam, and 28 plain-English terms',
    body: [
      'Flip flashcards below to drill the core vocabulary, then check your mastery with the 16-question exam (2 questions per chapter) and use the searchable glossary anytime you encounter a term in the dashboard.',
    ],
    analogy: 'Short spaced recall locks terminology in permanently far faster than re-reading notes.',
    callout: 'Your exam progress updates live in the top-right mastery meter.',
  },
];

const MISSIONS = [
  { id: 'm1', title: 'Mission 1: The Locked Brake', q: 'In ALS-like (STMN2=0.10, SNPH=0.95), what dominates the kymograph?', opts: ['Vertical amber parked stripes + dropping NMJ ATP', 'Fast green diagonal highways with rising ATP'], ans: 0, exp: 'High SNPH freezes mitochondria mid-axon so distal ATP crashes below 1.50 mM.', action: { preset: 'stmn2-loss-snph-brake', label: 'Load ALS-like preset' } },
  { id: 'm2', title: 'Mission 2: Goldilocks 0.22', q: 'Compare complete SNPH KO (0.02) vs partial SNPH (0.22) at 120 s calibrated:', opts: ['0.22 beats 0.02 by keeping distal retention', '0.02 always crushes 0.22'], ans: 0, exp: 'v7-H4 (n=40): 0.22 hit 20.29 mM vs 18.49 mM at 0.02 (+1.79 mM, t=+2.18) and 3.24 mM at 0.82.', action: { preset: 'v7-goldilocks-022', label: 'Load Goldilocks 0.22' } },
  { id: 'm3', title: 'Mission 3: Twin Axons (Same Seed)', q: 'In Twin Axons (Release vs Dual rescue on seed 7), what changes first?', opts: ['Dual keeps track integrity higher and fewer jams', 'Both universes have identical random drift'], ans: 0, exp: 'Restoring STMN2 repairs broken rails so Dual sustains lower jams and higher chronic ATP.', action: { twin: true, label: 'Start Twin Axons' } },
  { id: 'm4', title: 'Mission 4: Zoomable Microscope', q: 'Inside the 200 um microscope, what signals a toxic ROS hotspot?', opts: ['Crimson background haze + low organelle health', 'Bright blue arrow pointing right'], ans: 0, exp: 'Red haze shows diffused ROS; cyan glow shows synaptic Ca2+. Click any organelle to read its SNPH and state reason.', action: { micro: true, label: 'Open Microscope' } },
  { id: 'm5', title: 'Mission 5: Honest 10/10 Calibration', q: 'Why does v8 split 10 targets into 4 anchors + 6 emergent?', opts: ['To distinguish hard-coded inputs from model predictions', 'Just to rename the table'], ans: 0, exp: 'Density and diffusion are inputs (anchors); motile pool, velocity, recovery, and 300 s homeostasis emerge from simulation rules.', action: { preset: 'v7-calibrated-9of9', label: 'Load v8 10/10 preset' } },
];

const FLASHCARDS = [
  ['TDP-43', 'Nuclear RNA editor lost in >97% of ALS; its absence breaks STMN2 splicing.'],
  ['STMN2', 'Stathmin-2: protects and repairs microtubule tracks along the axon.'],
  ['SNPH', 'Syntaphilin: parking brake clamping mitochondria onto microtubule rails.'],
  ['NMJ', 'Neuromuscular junction: synapse where motor neuron activates muscle.'],
  ['ATP', 'Universal energy molecule; NMJ survives when ATP >= 1.50 mM and health >= 0.50.'],
  ['Kinesin vs Dynein', 'Kinesin walks toward the NMJ (+); dynein returns worn cargo to the soma (-).'],
  ['Miro1 / Ca2+', 'Calcium sensor that pauses kinesin near active synapses to focus energy supply.'],
  ['RIRR (ROS)', 'ROS-induced ROS release: damaged mitochondria leak exhaust that damages neighbors.'],
  ['Mitophagy', 'Clearance of depolarized mitochondria before they poison neighbors with ROS.'],
  ['Asymmetric Fission', 'Splitting a mitochondrion into one healthier daughter and one damaged half for recycling.'],
  ['Anchor vs Emergent', 'Anchors are direct input parameters; emergent targets must arise from the equations.'],
  ['Holm-Bonferroni', 'Multiplicity correction preventing false alarms when testing many contrasts at once.'],
];

const GLOSSARY = [
  ['Motor neuron', 'axon_length', 'Nerve cell commanding muscle.', 'Power plant wired to a distant resort.'],
  ['Soma', 'x = 0 um', 'Cell body making RNA and fresh mitochondria.', 'Main depot at mile 0.'],
  ['Axon', 'axon_length', 'Slender cable up to 1 m long.', 'Multi-lane railway corridor.'],
  ['NMJ', 'nmj_demand', 'Neuromuscular junction plug onto muscle.', 'Power outlet feeding muscle.'],
  ['ATP', 'distal_atp', 'Cellular energy currency (bookkeeping units).', 'Rechargeable electricity/cash.'],
  ['DNA / RNA / Splicing', 'upstream ALS', 'Blueprint -> trimmed draft -> protein machine.', 'Editing a manual before printing.'],
  ['TDP-43', 'upstream ALS', 'Splicing regulator lost from nucleus in ALS.', 'Chief editor missing from the desk.'],
  ['STMN2', 'stmn2', 'Repairs microtubules and curbs catastrophe.', 'Track maintenance foreman.'],
  ['Microtubule', 'lanes', 'Hollow parallel tracks carrying organelles.', 'Steel highway lanes.'],
  ['Lane switching', 'lane_switch_rate', 'Sidestepping onto adjacent intact rail.', 'Changing lanes around cones.'],
  ['Mitochondria', 'mito_count', 'Mobile ATP factories and Ca2+ buffers.', 'Electric battery packs on rails.'],
  ['Kinesin', 'kinesin_fast', 'Anterograde motor walking toward NMJ.', 'Eastbound cargo locomotive.'],
  ['Dynein', 'dynein_fast', 'Retrograde motor towing cargo to soma.', 'Westbound tow truck.'],
  ['SNPH', 'snph_anchor', 'Syntaphilin anchor creating stationary pool.', 'Emergency parking brake.'],
  ['Miro1 / Ca2+', 'miro_ca_arrest', 'Ca2+ brake halting kinesin at synapses.', 'Auto-stop at busy stations.'],
  ['ROS / RIRR', 'ros_damage_leak', 'Self-amplifying oxidative exhaust loop.', 'Corrosive leak rusting neighbors.'],
  ['Mitophagy', 'mitophagy_rate', 'Clears depolarized organelles locally.', 'Roadside tow removing junkers.'],
  ['Asymmetric fission', 'fission_asymmetry', 'Conserves mean health while isolating damage.', 'Splitting good battery cells from bad.'],
  ['PCr shuttle', 'pcr_shuttle', 'Fast-diffusing energy reserve buffer.', 'Express battery courier.'],
  ['Glycolysis / Lactate', 'glycolysis_rate', 'Backup local ATP generator with lactate.', 'Small portable generator.'],
  ['NMJ retraction', 'nmj_retract_rate', 'Irreversible physical pullback of terminal.', 'Unplugging and shortening the cable.'],
  ['FF vs S neuron', 'preset', 'Fast-fatigable (vulnerable) vs Slow/oculomotor.', 'Heavy long-haul vs nimble courier.'],
  ['Kymograph', '#kymo', 'Space-vs-time streak plot of organelle motion.', 'Time-lapse highway photo.'],
  ['SoA (0 allocs)', 'engine', 'Flat parallel arrays avoiding heap GC.', 'Tightly packed tool trays.'],
  ['ChaCha8 CRN', 'seed', 'Deterministic RNG sharing identical seeds.', 'Same deck shuffled identically.'],
  ['Anchor vs Emergent', 'target_kind', 'Input constant vs predicted output phenotype.', 'Given vs solved exam question.'],
  ['Holm-Bonferroni', 'p_adj_holm', 'Controls family-wise false-positive rate.', 'Stricter bar for many tests.'],
  ['BCa / Kaplan-Meier', 'discovery', 'Skew-safe CI and time-to-collapse curve.', 'Honest error bar & survival clock.'],
];

const QUIZ = [
  [0, 'What job does TDP-43 normally perform in the nucleus?', ['Properly splices RNA drafts such as STMN2.', 'Directly contracts muscle fibers.', 'Clears ROS from blood vessels.'], 0, 'Loss of nuclear TDP-43 triggers cryptic splicing that destroys STMN2 mRNA.'],
  [0, 'What defines NMJ survival in ALS Axon Lab?', ['Distal ATP >= 1.50 mM AND NMJ health >= 0.50.', 'ROS >= 1.0 mM.', 'Zero mitochondria left.'], 0, 'Both energy and health gates must stay above threshold.'],
  [1, 'Which motor pulls mitochondria outward toward the muscle (NMJ)?', ['Kinesin (anterograde).', 'Dynein (retrograde).', 'SNPH.'], 0, 'Kinesin moves anterograde; dynein returns cargo to the soma.'],
  [1, 'What is the everyday analogy for SNPH?', ['A parking brake clamping mitochondria to rails.', 'A track repair crew.', 'An emergency backup generator.'], 0, 'SNPH docks mitochondria into the stationary pool (Kang et al., Cell 2008).'],
  [2, 'What happens when ROS leak runs with zero mitophagy?', ['Damaged organelles poison neighbors in an autocatalytic RIRR runaway.', 'Microtubules double in strength.', 'ATP stops decaying.'], 0, 'Chase-1A showed a sharp extinction cliff at leak = 0.020 without mitophagy.'],
  [2, 'How does v8 asymmetric fission improve physical rigor?', ['It conserves mean health while segregating damage into one daughter for mitophagy.', 'It gives every daughter free bonus health forever.', 'It deletes all healthy mitochondria.'], 0, 'Twig et al. (EMBO J 2008) showed depolarizing fission isolates damaged halves.'],
  [3, 'Why did we keep the falsified v7 pulsed SNPH result in RESULTS.md?', ['Honest science records negative/falsified findings rather than hiding them.', 'Because git refused to delete it.', 'To slow down CI.'], 0, 'Falsifying slow pulsed chronotherapy pinpointed Jensen inequality and jam spikes.'],
  [3, 'What caused the v7 9/9 Dual rescue collapse at 480 s?', ['Mitochondrial senescence (fission/fusion 0.0006, fast health_decay) despite intact tracks.', 'Track integrity falling to zero.', 'Browser memory leak.'], 0, 'Chase-4 proved tracks stayed at 0.936 while mean mito health fell 0.178 -> 0.016.'],
  [4, 'Why does BenchmarkStep800 show 0 allocs/tick?', ['Flat Struct-of-Arrays (SoA) slices avoid per-organelle heap objects.', 'It skips running the simulation.', 'It runs inside JavaScript.'], 0, 'SoA keeps hot loops cache-friendly and GC-free.'],
  [4, 'What does Crank-Nicolson solve in the engine?', ['Unconditionally stable PDE diffusion of ATP, PCr, stress, ROS, and Ca2+.', 'Random seed generation.', 'HTML button layout.'], 0, 'Implicit tridiagonal solves prevent numerical blow-up at large D or dt.'],
  [5, 'Which target is an INPUT ANCHOR rather than an emergent phenotype?', ['atp_diffusion (set directly to 86 um^2/s).', 'motile_fraction_healthy.', 'healthy_homeostasis_300s.'], 0, 'Anchors set inputs directly; emergent targets must arise from simulation dynamics.'],
  [5, 'Why apply Holm-Bonferroni correction in Discovery sweeps?', ['To control false alarms when testing many pairwise contrasts simultaneously.', 'To force p-values smaller.', 'To replace seeds.'], 0, 'Multiple testing inflates false positives unless adjusted.'],
  [6, 'In Twin Axons, why run Universe A and B on identical seeds?', ['To cancel out random layout luck (common random numbers).', 'To render half the pixels.', 'To skip ATP diffusion.'], 0, 'Pairing on identical seeds isolates only the intervention effect.'],
  [6, 'On a kymograph (x = position, y = time down), vertical amber lines mean:', ['Mitochondria parked stationary by SNPH.', 'Fast delivery toward the NMJ.', 'Deleted mitochondria.'], 0, 'Diagonal streaks = movement; vertical lines = parked or jammed.'],
  [7, 'What did v7-H4 prove about the partial-SNPH Goldilocks peak?', ['It survived 9/9 calibration at 120 s (0.22 beat 0.02 by +1.79 mM and 0.82 by +17.05 mM).', 'It vanished when calibrated.', 'Only KO 0.02 survived.'], 0, 'Both 0.12 and 0.22 beat KO and high brake on matched seeds.'],
  [7, 'In Chase-5, how did slow 120 s pulsed SNPH compare with its time-averaged static anchor?', ['It lost across every duty cycle (up to -3.76 mM, t=-3.39) and raised jams.', 'It doubled ATP over static equivalent.', 'They were always identical.'], 0, 'Alternating ON/OFF bursts create transient jam spikes and lose via Jensen inequality.'],
];

let activeChap = 0;
let selectedPart = 'axon';
let selectedCausal = 'mitoqc';
let mitophagyOn = true;
const quizChoice = new Map();
const missionChoice = new Map();
const flippedCards = new Set();
let glossaryQuery = '';
let toy = { stmn2: 0.7, snph: 0.3, ros: 0.06 };
let toyRaf = null;
let toyEntities = [];
let toyKymoRows = [];
let toyTick = 0;

function resetToy() {
  toyEntities = Array.from({ length: 24 }, (_, i) => ({
    x: (i / 24) * 0.92 + 0.04, lane: i % 4, dir: i % 3 === 0 ? -1 : 1,
    health: 0.95, docked: false, jammed: false,
  }));
  toyKymoRows = [];
  toyTick = 0;
}

function stepToy() {
  toyTick++;
  const breakProb = Math.max(0.01, (1 - toy.stmn2) * 0.12 + toy.ros * 0.16);
  const repairProb = toy.stmn2 * 0.06;
  for (let i = 0; i < toyEntities.length; i++) {
    const e = toyEntities[i];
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
    if (toy.ros > 0.04 && Math.random() < toy.ros * 0.04) {
      e.health = Math.max(0.1, e.health - 0.03);
    } else if (e.x < 0.08) {
      e.health = 1.0;
    }
    if (mitophagyOn && e.health < 0.28 && Math.random() < 0.08) {
      // Respawn healthy replacement at soma (x ~ 0.04).
      e.x = 0.04; e.dir = 1; e.health = 0.98; e.docked = false; e.jammed = false;
      continue;
    }
    if (!e.docked && !e.jammed) {
      e.x += e.dir * (0.003 + 0.003 * toy.stmn2);
      if (e.x > 0.95) { e.x = 0.95; e.dir = -1; }
      if (e.x < 0.05) { e.x = 0.05; e.dir = 1; }
    }
  }
  if (toyTick % 2 === 0) {
    toyKymoRows.push(toyEntities.map((e) => ({ x: e.x, c: e.jammed ? 'jam' : (e.docked ? 'dock' : (e.dir > 0 ? 'ant' : 'ret')) })));
    if (toyKymoRows.length > 52) toyKymoRows.shift();
  }
}

function drawToyCanvas() {
  const cv = $('academy-canvas');
  if (!cv) return;
  const pal = canvasPalette();
  const ctx = cv.getContext('2d');
  if (!ctx) return;
  const W = cv.width, H = cv.height;
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, W, H);
  const laneTop = 26, laneH = 92, x0 = 56, gw = W - 112;
  if (toy.ros > 0.04) {
    const sick = toyEntities.filter((e) => e.health < 0.4).length / Math.max(1, toyEntities.length);
    ctx.fillStyle = 'rgba(220, 38, 38, ' + Math.min(0.38, toy.ros * 0.35 + sick * 0.3).toFixed(2) + ')';
    ctx.fillRect(x0, laneTop, gw, laneH);
  }
  ctx.fillStyle = pal.light ? '#cbd5e1' : '#1e293b';
  ctx.fillRect(8, laneTop, 42, laneH);
  ctx.fillRect(x0 + gw + 6, laneTop, 42, laneH);
  ctx.fillStyle = pal.text;
  ctx.font = '12px ui-monospace, monospace';
  ctx.textAlign = 'center';
  ctx.fillText('Soma', 29, laneTop + laneH / 2 + 4);
  ctx.fillText('NMJ', x0 + gw + 27, laneTop + laneH / 2 + 4);
  for (let l = 0; l < 4; l++) {
    const cy = laneTop + (l + 0.5) * (laneH / 4);
    ctx.strokeStyle = toy.stmn2 < 0.35 ? '#e69f00' : (pal.light ? '#64748b' : '#475569');
    ctx.lineWidth = 2;
    ctx.beginPath(); ctx.moveTo(x0, cy); ctx.lineTo(x0 + gw, cy); ctx.stroke();
  }
  let distalHealthy = 0;
  for (const e of toyEntities) {
    const px = x0 + e.x * gw, py = laneTop + (e.lane + 0.5) * (laneH / 4);
    if (e.x > 0.7) distalHealthy += e.health;
    ctx.globalAlpha = Math.max(0.35, e.health);
    ctx.fillStyle = e.jammed ? '#ff5a3c' : (e.docked ? '#e69f00' : (e.dir > 0 ? '#46c99a' : '#56b4e9'));
    ctx.beginPath(); ctx.roundRect(px - 7, py - 4, 14, 8, 4); ctx.fill();
  }
  ctx.globalAlpha = 1;
  const estATP = Math.max(0, Math.min(28, distalHealthy * 4.2 + toy.stmn2 * 3 - toy.ros * (mitophagyOn ? 6 : 16)));
  ctx.fillStyle = pal.muted; ctx.textAlign = 'left';
  ctx.fillText('Axon lanes (green=to NMJ, blue=to Soma, amber=parked, red=jammed)', x0, 17);
  ctx.textAlign = 'right';
  ctx.fillStyle = estATP >= 1.5 ? '#46c99a' : '#ff5a3c';
  ctx.fillText('Toy ATP: ' + estATP.toFixed(1) + ' mM' + (mitophagyOn ? ' (QC ON)' : ' (QC OFF)'), W - 12, 17);
  const kTop = 138, kH = H - kTop - 10;
  ctx.fillStyle = pal.muted; ctx.textAlign = 'left';
  ctx.fillText('Live Kymograph (diagonal = moving, vertical = parked/jammed)', x0, kTop - 5);
  ctx.strokeStyle = pal.axis; ctx.strokeRect(x0, kTop, gw, kH);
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
        preset_a: 'stmn2-loss-snph-release', preset_b: 'dual-rescue', seed: 7, speed: 8,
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

function buildCausalSVG(onSelect) {
  const ns = 'http://www.w3.org/2000/svg';
  const wrap = document.createElement('div');
  wrap.className = 'academy-svg-wrap';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 740 225');
  svg.setAttribute('class', 'academy-causal-svg');
  svg.setAttribute('aria-label', 'Clickable 8-node ALS causal feedback loop diagram');

  const nodeMap = new Map(CAUSAL_NODES.map((n) => [n.id, n]));
  CAUSAL_EDGES.forEach(([from, to]) => {
    const a = nodeMap.get(from);
    const b = nodeMap.get(to);
    const active = from === selectedCausal || to === selectedCausal;
    const line = document.createElementNS(ns, 'line');
    line.setAttribute('x1', String(a.x + 52));
    line.setAttribute('y1', String(a.y + 20));
    line.setAttribute('x2', String(b.x + 52));
    line.setAttribute('y2', String(b.y + 20));
    line.setAttribute('stroke', active ? '#46c99a' : '#64748b');
    line.setAttribute('stroke-width', active ? '2.8' : '1.3');
    line.setAttribute('opacity', active ? '1' : '0.35');
    svg.appendChild(line);
  });

  CAUSAL_NODES.forEach((n) => {
    const g = document.createElementNS(ns, 'g');
    g.setAttribute('class', 'academy-node');
    g.setAttribute('data-causal-node', n.id);
    const active = n.id === selectedCausal;
    const rect = document.createElementNS(ns, 'rect');
    rect.setAttribute('x', String(n.x));
    rect.setAttribute('y', String(n.y));
    rect.setAttribute('width', '104');
    rect.setAttribute('height', '40');
    rect.setAttribute('rx', '8');
    rect.setAttribute('fill', active ? '#0f766e' : '#1e293b');
    rect.setAttribute('stroke', active ? '#46c99a' : '#64748b');
    rect.setAttribute('stroke-width', active ? '2.5' : '1');
    const txt = document.createElementNS(ns, 'text');
    txt.setAttribute('x', String(n.x + 52));
    txt.setAttribute('y', String(n.y + 24));
    txt.setAttribute('text-anchor', 'middle');
    txt.setAttribute('fill', '#f8fafc');
    txt.setAttribute('font-size', '11');
    txt.setAttribute('font-family', 'ui-monospace, monospace');
    txt.textContent = n.label;
    g.append(rect, txt);
    g.addEventListener('click', () => onSelect(n.id));
    svg.appendChild(g);
  });
  wrap.appendChild(svg);
  return wrap;
}

function quizScore() {
  let right = 0;
  QUIZ.forEach((q, i) => { if (quizChoice.get(i) === q[3]) right++; });
  return right;
}

function renderAcademy() {
  const root = $('academy-root');
  if (!root) return;
  root.textContent = '';

  const shell = document.createElement('div');
  shell.className = 'academy-shell';

  // Hero + mastery meter.
  const hero = document.createElement('div');
  hero.className = 'panel academy-hero';
  const ht = document.createElement('div');
  const h2 = document.createElement('h2');
  h2.textContent = 'Zero-to-Hero ALS & Simulator Masterclass (8 Chapters)';
  const hp = document.createElement('p');
  hp.className = 'hint';
  hp.textContent = 'Zero biology background needed. Interactive causal diagram, v1-v8 history, math tour, rigor bootcamp, Predict-then-Launch missions, flashcards, 16-question exam, and 28-term glossary.';
  ht.append(h2, hp);
  const sb = document.createElement('div');
  sb.className = 'academy-score-box';
  const sc = quizScore();
  const prog = document.createElement('progress');
  prog.max = QUIZ.length;
  prog.value = sc;
  const sl = document.createElement('span');
  sl.className = 'mono hint';
  sl.id = 'academy-score';
  sl.textContent = sc + '/' + QUIZ.length + ' exam';
  sb.append(prog, sl);
  hero.append(ht, sb);
  shell.appendChild(hero);

  const stLine = document.createElement('p');
  stLine.className = 'status-line';
  stLine.id = 'academy-status';
  stLine.setAttribute('aria-live', 'polite');
  shell.appendChild(stLine);

  // 8-chapter stepper.
  const steps = document.createElement('div');
  steps.className = 'academy-steps academy-steps-8';
  CHAPTERS.forEach((m, i) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'academy-step' + (i === activeChap ? ' is-active' : '');
    b.dataset.academyMod = String(i);
    const modDone = QUIZ.map((q, qi) => ({ q, qi })).filter((x) => x.q[0] === i).every((x) => quizChoice.get(x.qi) === x.q[3]);
    if (modDone) b.classList.add('is-done');
    const sn = document.createElement('span');
    sn.className = 'academy-step-num';
    sn.textContent = 'CH ' + m.num + (modDone ? ' (done)' : '');
    const st = document.createElement('span');
    st.textContent = m.title;
    b.append(sn, st);
    b.addEventListener('click', () => { activeChap = i; renderAcademy(); });
    steps.appendChild(b);
  });
  shell.appendChild(steps);

  // Active chapter panel.
  const mod = CHAPTERS[activeChap];
  const lesson = document.createElement('div');
  lesson.className = 'panel academy-lesson';
  const lh = document.createElement('h3');
  lh.textContent = mod.num + '. ' + mod.title;
  const lsub = document.createElement('p');
  lsub.className = 'hint';
  lsub.textContent = mod.sub;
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

  // Chapter 3: interactive clickable 8-node causal loop diagram.
  if (activeChap === 2) {
    const svgEl = buildCausalSVG((id) => { selectedCausal = id; renderAcademy(); });
    const info = document.createElement('p');
    info.className = 'hint';
    info.id = 'academy-causal-info';
    const cur = CAUSAL_NODES.find((n) => n.id === selectedCausal);
    const links = CAUSAL_EDGES.filter(([f, t]) => f === selectedCausal || t === selectedCausal).map(([f, t, lbl]) => f + ' -> ' + t + ' (' + lbl + ')').join(' | ');
    info.textContent = cur.label + ': ' + cur.desc + ' Links: ' + links;
    lesson.append(svgEl, info);
  }

  // Chapter 4: v1 -> v8 timeline.
  if (activeChap === 3) {
    const tl = document.createElement('div');
    tl.className = 'academy-timeline';
    TIMELINE.forEach((item) => {
      const card = document.createElement('div');
      card.className = 'academy-tl-card';
      const v = document.createElement('div');
      v.className = 'mono hint';
      v.textContent = item.ver;
      const t = document.createElement('strong');
      t.textContent = item.title;
      const p = document.createElement('div');
      p.textContent = item.text;
      card.append(v, t, p);
      tl.appendChild(card);
    });
    lesson.appendChild(tl);
  }

  // Chapter 7: 5 Predict -> Run -> Explain missions.
  if (activeChap === 6) {
    const mg = document.createElement('div');
    mg.className = 'academy-mission-grid';
    MISSIONS.forEach((ms) => {
      const card = document.createElement('div');
      card.className = 'academy-mission-card';
      const title = document.createElement('strong');
      title.textContent = ms.title;
      const q = document.createElement('div');
      q.textContent = ms.q;
      const picked = missionChoice.get(ms.id);
      ms.opts.forEach((opt, oi) => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'academy-opt' + (picked != null ? (oi === ms.ans ? ' is-correct' : (oi === picked ? ' is-wrong' : '')) : '');
        b.textContent = opt;
        b.addEventListener('click', () => { missionChoice.set(ms.id, oi); renderAcademy(); });
        card.appendChild(b);
      });
      if (picked != null) {
        const ex = document.createElement('p');
        ex.className = 'academy-explain';
        ex.textContent = (picked === ms.ans ? 'Spot on. ' : 'Check live! ') + ms.exp;
        const go = document.createElement('button');
        go.type = 'button';
        go.className = 'btn btn-compact primary';
        go.textContent = ms.action.label;
        go.addEventListener('click', () => launchLiveDemo(ms.action));
        card.append(ex, go);
      }
      mg.appendChild(card);
    });
    lesson.appendChild(mg);
  }

  const nav = document.createElement('div');
  nav.className = 'academy-nav';
  const prev = document.createElement('button');
  prev.type = 'button';
  prev.className = 'btn btn-compact';
  prev.textContent = 'Previous chapter';
  prev.disabled = activeChap === 0;
  prev.addEventListener('click', () => { activeChap = Math.max(0, activeChap - 1); renderAcademy(); });
  const next = document.createElement('button');
  next.type = 'button';
  next.className = 'btn btn-compact primary';
  next.textContent = activeChap === CHAPTERS.length - 1 ? 'Jump to Glossary' : 'Next chapter';
  next.addEventListener('click', () => {
    if (activeChap < CHAPTERS.length - 1) { activeChap++; renderAcademy(); }
    else { const g = $('academy-glossary'); if (g) g.scrollIntoView({ behavior: 'smooth' }); }
  });
  nav.append(prev, next);
  lesson.appendChild(nav);
  shell.appendChild(lesson);

  // Interactive Mini-Axon & Mitophagy Sandbox.
  const sand = document.createElement('div');
  sand.className = 'panel';
  const sh = document.createElement('div');
  sh.className = 'panel-head';
  const stitle = document.createElement('h3');
  stitle.textContent = 'Interactive Mini-Axon, Mitophagy & Kymograph Sandbox';
  const rst = document.createElement('button');
  rst.type = 'button';
  rst.className = 'btn btn-compact';
  rst.textContent = 'Reset sandbox';
  rst.addEventListener('click', () => { resetToy(); drawToyCanvas(); });
  sh.append(stitle, rst);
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
    inp.type = 'range'; inp.min = String(min); inp.max = String(max); inp.step = String(step); inp.value = String(toy[k]);
    inp.addEventListener('input', () => { toy[k] = Number(inp.value); sp.textContent = label + ': ' + toy[k].toFixed(2); });
    lbl.append(sp, inp);
    controls.appendChild(lbl);
  });
  const toggleRow = document.createElement('div');
  toggleRow.className = 'academy-toggle-row';
  const mqLabel = document.createElement('label');
  const mqChk = document.createElement('input');
  mqChk.type = 'checkbox';
  mqChk.id = 'academy-mitoqc-toggle';
  mqChk.checked = mitophagyOn;
  mqChk.addEventListener('change', () => { mitophagyOn = mqChk.checked; drawToyCanvas(); });
  mqLabel.append(mqChk, document.createTextNode(' Enable axonal mitophagy quality control (v8)'));
  toggleRow.appendChild(mqLabel);
  sand.append(controls, toggleRow);

  const cv = document.createElement('canvas');
  cv.id = 'academy-canvas'; cv.className = 'academy-canvas'; cv.width = 920; cv.height = 240;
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
    b.type = 'button'; b.className = 'chip chip-compact';
    b.setAttribute('aria-pressed', k === selectedPart ? 'true' : 'false');
    b.textContent = k.toUpperCase();
    b.addEventListener('click', () => {
      selectedPart = k; partOut.textContent = PART_INFO[k];
      parts.querySelectorAll('button').forEach((x) => x.setAttribute('aria-pressed', x === b ? 'true' : 'false'));
    });
    parts.appendChild(b);
  });
  sand.append(parts, partOut);
  shell.appendChild(sand);

  // 12 Flippable Flashcards.
  const fPanel = document.createElement('div');
  fPanel.className = 'panel';
  const fh = document.createElement('h3');
  fh.textContent = '12 Flippable Flashcards (Click to Reveal)';
  const fg = document.createElement('div');
  fg.className = 'academy-flash-grid';
  FLASHCARDS.forEach(([front, back], fi) => {
    const b = document.createElement('button');
    b.type = 'button';
    const flipped = flippedCards.has(fi);
    b.className = 'academy-flashcard' + (flipped ? ' is-flipped' : '');
    b.dataset.flashIdx = String(fi);
    const top = document.createElement('span');
    top.className = 'mono hint';
    top.textContent = flipped ? 'ANSWER' : 'CARD ' + (fi + 1) + ' (click to flip)';
    const body = document.createElement('strong');
    body.textContent = flipped ? back : front;
    b.append(top, body);
    b.addEventListener('click', () => {
      if (flippedCards.has(fi)) flippedCards.delete(fi);
      else flippedCards.add(fi);
      renderAcademy();
    });
    fg.appendChild(b);
  });
  fPanel.append(fh, fg);
  shell.appendChild(fPanel);

  // 16-Question Mastery Exam.
  const qPanel = document.createElement('div');
  qPanel.className = 'panel';
  const qh = document.createElement('div');
  qh.className = 'panel-head';
  const qt = document.createElement('h3');
  qt.textContent = '16-Question Mastery Exam (2 per chapter)';
  const qr = document.createElement('button');
  qr.type = 'button'; qr.className = 'btn btn-compact'; qr.textContent = 'Retry exam';
  qr.addEventListener('click', () => { quizChoice.clear(); renderAcademy(); });
  qh.append(qt, qr);
  qPanel.appendChild(qh);
  QUIZ.forEach((item, qi) => {
    const wrap = document.createElement('div');
    wrap.className = 'academy-quiz-item';
    const qText = document.createElement('p');
    qText.className = 'academy-quiz-q';
    qText.textContent = 'Q' + (qi + 1) + ' (Ch ' + (item[0] + 1) + '): ' + item[1];
    const opts = document.createElement('div');
    opts.className = 'academy-quiz-opts';
    const picked = quizChoice.get(qi);
    item[2].forEach((opt, oi) => {
      const b = document.createElement('button');
      b.type = 'button'; b.className = 'academy-opt';
      if (picked != null) {
        b.disabled = true;
        if (oi === item[3]) b.classList.add('is-correct');
        else if (oi === picked) b.classList.add('is-wrong');
      }
      b.textContent = opt;
      b.addEventListener('click', () => { quizChoice.set(qi, oi); renderAcademy(); });
      opts.appendChild(b);
    });
    wrap.append(qText, opts);
    if (picked != null) {
      const ex = document.createElement('p');
      ex.className = 'academy-explain';
      ex.textContent = (picked === item[3] ? 'Correct. ' : 'Not quite. ') + item[4];
      wrap.appendChild(ex);
    }
    qPanel.appendChild(wrap);
  });
  shell.appendChild(qPanel);

  // Searchable 28-term Glossary.
  const gPanel = document.createElement('div');
  gPanel.className = 'panel'; gPanel.id = 'academy-glossary';
  const gh = document.createElement('div');
  gh.className = 'panel-head';
  const gt = document.createElement('h3');
  gt.textContent = 'Plain-English Glossary (28 terms)';
  const gi = document.createElement('input');
  gi.type = 'search'; gi.id = 'academy-glossary-search';
  gi.placeholder = 'Filter terms (e.g. mitophagy, SNPH, Holm)';
  gi.setAttribute('aria-label', 'Filter glossary terms');
  gi.value = glossaryQuery;
  gh.append(gt, gi);
  gPanel.appendChild(gh);

  const gGrid = document.createElement('div');
  gGrid.className = 'academy-glossary-grid';
  const fillGlossary = () => {
    gGrid.textContent = '';
    const q = glossaryQuery.trim().toLowerCase();
    const rows = GLOSSARY.filter((x) => !q || x.join(' ').toLowerCase().includes(q));
    if (!rows.length) {
      const p = document.createElement('p'); p.className = 'hint'; p.textContent = 'No matching terms.';
      gGrid.appendChild(p); return;
    }
    rows.forEach(([t, k, d, a]) => {
      const card = document.createElement('div'); card.className = 'academy-term';
      const st = document.createElement('strong'); st.textContent = t;
      const ky = document.createElement('div'); ky.className = 'mono'; ky.textContent = k;
      const df = document.createElement('div'); df.textContent = d;
      const an = document.createElement('div'); an.className = 'hint'; an.textContent = 'Analogy: ' + a;
      card.append(st, ky, df, an);
      gGrid.appendChild(card);
    });
  };
  gi.addEventListener('input', () => { glossaryQuery = gi.value; fillGlossary(); });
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
  if (themeBtn) themeBtn.addEventListener('click', () => setTimeout(drawToyCanvas, 20));
}

export function openAcademy() {
  hooks.selectTab('guide');
  if (hooks.applyGuideGroup) hooks.applyGuideGroup('academy');
  drawToyCanvas();
}

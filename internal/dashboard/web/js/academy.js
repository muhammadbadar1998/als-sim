import { $, hooks, postJSON, setStatus, state } from './state.js';
import { canvasPalette } from './theme.js';

const STORAGE_KEY = 'als-academy-v2';

const PART_INFO = {
  soma: 'Soma (cell body, x = 0 um): control room in the spine that makes new mitochondria and recycles old ones.',
  axon: 'Axon (0 to 2000+ um): a microscopic cable lined with parallel microtubule lanes stretching up to 1 meter in humans.',
  nmj: 'NMJ (Neuromuscular Junction, x = L): plug connecting the nerve to muscle. Survives if distal ATP >= 1.50 mM AND NMJ health >= 0.50.',
  mito: 'Mitochondria: mobile rechargeable batteries generating ATP and soaking up calcium. Sick ones leak ROS until cleared by mitophagy.',
  stmn2: 'STMN2 (Stathmin-2): track maintenance crew. TDP-43 controls its RNA splicing; when STMN2 drops, rails fray and fail to heal.',
  snph: 'SNPH (Syntaphilin): parking brake clamping mitochondria to rails. Partial braking (~0.22) balances delivery and distal retention.',
  mitoqc: 'Mitophagy (PINK1/Parkin): on-site recycling crew that removes worn-out mitochondria before they trigger a ROS chain reaction.',
};

const STAGES = [
  'Stage 1: The 1-Meter Power Cable',
  'Stage 2: Reading the Live Lab',
  'Stage 3: Surprising Paradoxes (v7-v9)',
  'Stage 4: Thinking Like a Scientist',
];

const BITES = [
  {
    id: 'b01', num: '01', stage: 0, title: 'Why Motor Neurons Starve at the Tip',
    hook: 'Imagine one power plant in your spine wired to a ski resort a mile away. When fuel stops arriving, the resort goes dark long before the plant breaks down.',
    diagram: 'cable',
    bio: 'Motor neuron axons can reach 1 meter long. The far muscle plug is the neuromuscular junction (NMJ); losing fuel there triggers dying-back degeneration.',
    sim: 'Survival rule: Distal ATP >= 1.50 mM AND NMJ health >= 0.50.',
    predQ: 'When energy delivery slows along the axon, which part fails first?',
    predOpts: ['The far muscle tip (NMJ)', 'The cell body (soma) in the spine'],
    predAns: 0,
    predExp: 'Distance magnifies every transport delay. The NMJ burns ATP nonstop and shrinks backward before the soma dies.',
    feynmanQ: 'In one sentence, why does a nerve cell lose its muscle connection before dying itself?',
    feynmanAns: 'Its far muscle tip depends on long-distance ATP delivery, so transport delays starve the tip first.',
    coach: {
      title: 'Watch the Baseline Axon',
      preset: 'baseline',
      steps: [
        'Press Play below (or Space) and watch green batteries travel left (soma) to right (NMJ).',
        'Check Distal NMJ ATP and NMJ status at the top: it survives above 1.50 mM ATP and 0.50 health.',
        'Notice the distance bar spans 0 um (spine) to 2000 um (muscle tip).',
      ],
    },
  },
  {
    id: 'b02', num: '02', stage: 0, title: 'TDP-43 & STMN2 (The Road-Repair Crew)',
    hook: 'DNA is the master manual, RNA is a trimmed photocopy, and a protein is the tool built from it. In ALS, the editor who trims that photocopy leaves the office.',
    diagram: 'splicing',
    bio: 'In >97% of ALS cases, nuclear TDP-43 mislocalizes. Without it, STMN2 RNA is cut wrong, leaving microtubule rails unable to repair themselves.',
    sim: 'Slider stmn2 (0 to 1) scales track repair and curbs catastrophe breaks.',
    predQ: 'When TDP-43 leaves the nucleus, what happens to STMN2 protein levels?',
    predOpts: ['STMN2 drops sharply because splicing breaks', 'STMN2 doubles to compensate'],
    predAns: 0,
    predExp: 'Cryptic splicing creates a dead-end RNA draft, starving axons of STMN2 track maintenance.',
    feynmanQ: 'Link TDP-43, STMN2, and microtubule tracks in one sentence.',
    feynmanAns: 'Losing nuclear TDP-43 breaks STMN2 RNA splicing, so microtubule rails stop repairing and fracture.',
    coach: {
      title: 'Watch Track Integrity Drop (STMN2 Loss)',
      preset: 'stmn2-loss',
      steps: [
        'Press Play and look at Mean track integrity compared to baseline.',
        'Look for amber/red broken segments appearing across the parallel lanes.',
        'Switch to 4x or 16x speed to see how breaks accumulate over time.',
      ],
    },
  },
  {
    id: 'b03', num: '03', stage: 0, title: 'Kinesin, Dynein & the SNPH Brake',
    hook: 'Two motor crews share the highway: eastbound trucks carry fresh batteries out, westbound tow trucks haul old ones home. SNPH is the emergency parking brake.',
    diagram: 'motors',
    bio: 'Kinesin walks anterograde (0 -> L), dynein returns retrograde (L -> 0), and syntaphilin (SNPH) docks mitochondria onto rails (Kang et al., Cell 2008).',
    sim: 'snph_anchor + snph_release govern how much of the fleet stays parked.',
    predQ: 'If you clamp the SNPH parking brake to 0.95, what happens to the NMJ?',
    predOpts: ['Batteries freeze mid-axon and distal ATP crashes', 'Extra batteries teleport to the muscle'],
    predAns: 0,
    predExp: 'Locked batteries turn into roadblocks mid-axon, choking supply to the distal tip.',
    feynmanQ: 'Why does the cell have a parking brake (SNPH) at all if movement matters?',
    feynmanAns: 'Without anchoring, batteries rush past busy spots and get washed back before delivering local ATP.',
    coach: {
      title: 'Compare Locked Brake (ALS-like)',
      preset: 'stmn2-loss-snph-brake',
      steps: [
        'Press Play and watch Stationary fraction climb high while Motile shrinks.',
        'Look at the kymograph: vertical amber stripes mean parked organelles, not moving delivery.',
        'Watch Distal NMJ ATP trend toward the 1.50 mM starvation line.',
      ],
    },
  },
  {
    id: 'b04', num: '04', stage: 1, title: 'Read a Kymograph in 10 Seconds',
    hook: 'Instead of watching a live movie frame by frame, stack every frame as a thin horizontal row, newest at the bottom. Instant speed radar.',
    diagram: 'kymo',
    bio: 'A kymograph plots axon position (x) left-to-right against time (y) top-to-bottom. Every streak is one organelle trajectory.',
    sim: 'Diagonal = moving (right: kinesin, left: dynein). Vertical = parked or jammed.',
    predQ: 'On a kymograph (time going downward), what does a straight vertical amber line mean?',
    predOpts: ['An organelle parked stationary in one spot', 'The fastest eastbound mitochondrion'],
    predAns: 0,
    predExp: 'Zero horizontal change over time draws a vertical line. Diagonal lines show speed and direction.',
    feynmanQ: 'How can you tell a healthy axon from a frozen one in a single glance at a kymograph?',
    feynmanAns: 'Healthy axons show criss-crossing diagonal streaks; frozen axons show mostly vertical stripes.',
    coach: {
      title: 'Read Live Kymograph Streaks',
      preset: 'dual-rescue',
      steps: [
        'Press Play at 4x speed to fill the kymograph quickly.',
        'Spot diagonal green (to NMJ) and blue (to soma) streaks.',
        'Use the scrubber slider after a few seconds to rewind and sync the KPI cards.',
      ],
    },
  },
  {
    id: 'b05', num: '05', stage: 1, title: 'Parked vs True Traffic Jams',
    hook: 'A car parked legally in a driveway is not a traffic jam. A pile-up behind a collapsed bridge is. This simulator tracks them separately.',
    diagram: 'jam',
    bio: 'Stationary fraction counts SNPH-docked organelles. True jam fraction counts motile cargo actively blocked by broken lanes or occupied neighbors.',
    sim: 'Check the Causal cargo state breakdown bar right under the KPIs.',
    predQ: 'Which color in the cargo breakdown bar reflects organelles blocked by broken rails?',
    predOpts: ['Jammed (block)', 'Demand-stopped'],
    predAns: 0,
    predExp: 'Lane switching lets cargo dodge single breaks, so true jams spike only when neighboring lanes fail or lock up too.',
    feynmanQ: 'Explain the difference between Stationary fraction and True jam fraction.',
    feynmanAns: 'Stationary organelles are intentionally docked by SNPH; jammed organelles want to move but hit a physical block.',
  },
  {
    id: 'b06', num: '06', stage: 1, title: 'Feedback Loops: Ca2+/Miro1 & ROS Runaway',
    hook: 'One smoking engine in a tunnel fills the air with soot that ruins the next engine. Without a tow truck, the whole tunnel stalls.',
    diagram: 'ros',
    bio: 'Damaged mitochondria leak ROS, oxidizing neighbors and rails (RIRR). Synaptic firing drives Ca2+ influx; healthy mitochondria buffer it while Miro1 pauses kinesin.',
    sim: 'Mitophagy removes depolarized units before ROS runs away (v8).',
    predQ: 'With ROS leak turned ON and zero mitophagy, what did v7 Chase-1A find?',
    predOpts: ['A sharp extinction cliff at leak = 0.020', 'Mitochondria grew stronger from ROS'],
    predAns: 0,
    predExp: 'Without clearance, ROS damage feeds itself until every battery dies and the axon collapses.',
    feynmanQ: 'Why do coupled loops make ALS collapse suddenly instead of smoothly?',
    feynmanAns: 'Positive feedback turns a small local fault into a self-amplifying chain reaction once clearance falls behind.',
    coach: {
      title: 'Inspect Organelles in the Microscope',
      micro: true,
      steps: [
        'Press Play for a few seconds so ROS and Ca2+ fields diffuse.',
        'Look at the Zoomable Microscope panel: crimson haze = ROS, cyan glow = synaptic Ca2+.',
        'Click any mitochondrion inside the microscope to inspect its health, SNPH, and state reason.',
      ],
    },
  },
  {
    id: 'b07', num: '07', stage: 2, title: 'Goldilocks Partial Braking (0.22 vs 0.02)',
    hook: 'If brakes lock you up, you might assume ripping out the brakes completely is best. It works briefly, then batteries rush right past the finish line.',
    diagram: 'goldilocks',
    bio: 'In Zhu & Sheng (JBC 2011), deleting snph completely failed to extend ALS mouse survival. In our model, partial anchoring (~0.22) balances flow and retention.',
    sim: 'v7-H4 (n=40, 120 s): SNPH 0.22 beat KO 0.02 (+1.79 mM) and locked 0.82 (+17.05 mM).',
    predQ: 'After 300 s burn-in equilibration with v8 mitophagy, how did the acute 0.22 peak change?',
    predOpts: ['It broadened into a 0.02..0.52 plateau (still crushing 0.82)', '0.82 suddenly became the winner'],
    predAns: 0,
    predExp: 'v8-H3 honesty check: equilibrated mitophagy widens the safe band to 0.02..0.52 (39.3-42.5 mM vs 22.9 mM at 0.82).',
    feynmanQ: 'Why does partial SNPH braking outperform locking the brake at 0.82-0.95?',
    feynmanAns: 'It clears mid-axon traffic jams while keeping enough anchoring for mitochondria to stay and power the NMJ.',
    coach: {
      title: 'Twin Axons: Release vs Dual Rescue',
      twin: true,
      steps: [
        'Both universes start on seed 7 (identical random layout, fair comparison).',
        'Press Play or watch Twin delta: Dual rescue keeps track integrity higher than Release alone.',
        'Compare Jam density and Distal ATP side by side as tracks age.',
      ],
    },
  },
  {
    id: 'b08', num: '08', stage: 2, title: 'The Healthy-but-Starved Illusion (v9-H1)',
    hook: 'If a fleet manager scraps every truck with a scratch, the remaining trucks look spotless on inspection, yet no groceries reach town.',
    diagram: 'illusion',
    bio: 'Over 900 s (v9-H1 Part 2), moderate mitophagy (0.05) cuts retraction -82.11 um vs 0.0. Hyper-mitophagy (0.20) looks amazing on average health (0.47) and ROS (0.028).',
    sim: 'Yet fleet count collapses 79.4% (908 -> 187), rebounding retraction to 234.3 um!',
    predQ: 'Why can high average mitochondrial health still coincide with severe NMJ retraction?',
    predOpts: ['Too few total mitochondria survive to deliver enough ATP', 'Healthy mitochondria produce negative ATP'],
    predAns: 0,
    predExp: 'Average quality ignores quantity. Clearing 79% of the fleet starves the tip unless biogenesis keeps pace.',
    feynmanQ: 'What hidden number must you check whenever average organelle health suddenly rises?',
    feynmanAns: 'Check total mitochondrial count, because aggressive clearance can leave a clean but nearly empty axon.',
  },
  {
    id: 'b09', num: '09', stage: 2, title: 'The L* ~ 2.2 mm Washout Shock & MCT1 Shield',
    hook: 'Evicting an old garrison works in a short fort where reinforcements arrive fast. On a massive frontier wall, pulling them back leaves the gate empty.',
    diagram: 'lstar',
    bio: 'v9-Chase-1 (constant density 0.4 mito/um): Dual022 rescues at 2000 um (-29.04 um) but flips sign past L* ~ 2,193 um, adding +46 to +117 um of retraction at 2500-4000 um.',
    sim: 'Pairing Dual022 with MCT1-coupled axonal glycolysis (g=4, clr=1) abolishes retraction to 0.0 um (25/25 survival).',
    predQ: 'What happens if you activate axonal glycolysis (g=4) while knocking out glial MCT1 (lactate_clearance=0.01)?',
    predOpts: ['It loses +82.01 um of protection to lactate choke', 'Protection doubles automatically'],
    predAns: 0,
    predExp: 'Lee et al. (Nature 2012) showed glial MCT1 clears/exchanges lactate. Without it, local glycolysis chokes on its own byproduct.',
    feynmanQ: 'Why did the exact same Dual022 therapy rescue 2000 um axons yet worsen 3500 um axons?',
    feynmanAns: 'It released resident distal batteries faster than soma replacements could cross the longer distance, creating a gap unless glycolysis bridged it.',
  },
  {
    id: 'b10', num: '10', stage: 3, title: 'Input Anchors vs Emergent Predictions',
    hook: 'Getting 10/10 on a test only proves understanding if you did not write the answer key directly into your calculator.',
    diagram: 'anchor',
    bio: 'v8 splits validation_targets.csv into 4 Input Anchors (density, ATP/PCr diffusion, STMN2 depletion) and 6 Emergent Phenotypes (motility, speed, fission/fusion, recovery, 300 s homeostasis).',
    sim: 'Check Parameters & Calibration -> Validation Targets to see each Anchor/Emergent badge.',
    predQ: 'Which target is an EMERGENT phenotype rather than a direct input anchor?',
    predOpts: ['healthy_homeostasis_300s', 'atp_diffusion (set to 86 um^2/s)'],
    predAns: 0,
    predExp: 'Survival and organelle health at 300 s must arise naturally from the physics equations, not a hardcoded slider.',
    feynmanQ: 'Why do honest models separate Input Anchors from Emergent targets?',
    feynmanAns: 'Anchors only set known starting values; emergent targets prove the underlying mechanics reproduce real behaviors.',
    coach: {
      title: 'Inspect the 10/10 Calibrated Preset',
      preset: 'v7-calibrated-9of9',
      steps: [
        'Press Play to observe the 4-lane calibrated axon (1,360 mitochondria matched to density).',
        'Open Parameters & Calibration to see all 4 Anchor + 6 Emergent targets.',
        'Check each parameter evidence badge (literature_range vs model_proxy).',
      ],
    },
  },
  {
    id: 'b11', num: '11', stage: 3, title: 'Paired Seeds, CIs & Holm-Bonferroni',
    hook: 'To test two race cars fairly, run them on the exact same weather and track. And if you flip 20 coins looking for luck, raise the bar for calling it skill.',
    diagram: 'stats',
    bio: 'Common Random Numbers (CRN) pair Universe A and B on identical seeds to shrink noise. Holm-Bonferroni adjusts p-values across multiple comparisons; BCa CIs handle skewed data.',
    sim: 'Every Discovery Workbench sweep auto-computes Holm-adjusted p, Cohen d, and BCa 95% CIs.',
    predQ: 'If you run 20 unrelated tests at raw p < 0.05, roughly how many false alarms happen by chance?',
    predOpts: ['About 1 false positive', 'Exactly zero'],
    predAns: 0,
    predExp: '1 in 20 equals 5%. Holm-Bonferroni tightens the cutoff so chance spikes do not masquerade as discoveries.',
    feynmanQ: 'Why pair two drug conditions on the exact same random seed?',
    feynmanAns: 'Identical starting randomness cancels out luck, isolating only the true effect of the treatment.',
  },
  {
    id: 'b12', num: '12', stage: 3, title: 'Pre-Symptomatic Biomarker Windows (v9-H5)',
    hook: 'Waiting until the bridge visibly collapses costs twice as much steel as reinforcing it when the early tremor gauge ticks up.',
    diagram: 'window',
    bio: 'Benatar et al. (Ann. Neurol. 2018) found serum/CSF NfL spikes ~12 months before clinical ALS onset. In v9-H5, triggering just 0.5 mM early (2.0 vs 1.5 mM) doubles preserved track integrity.',
    sim: 'At 2.0 mM: tracks 0.51 vs 0.26 (+0.250, p_holm=3.37e-5). At 2.5 mM: 25/25 survival.',
    predQ: 'In v9-H5, what improved dramatically when shifting the trigger from 1.5 to 2.0 mM?',
    predOpts: ['Mean track integrity (0.26 to 0.51, p_holm=3.37e-5)', 'Axon length shrunk by half'],
    predAns: 0,
    predExp: 'Early intervention saves rails before ATP-starved repair enters a vicious decline.',
    feynmanQ: 'What makes a pre-symptomatic biomarker valuable even before muscles look weak?',
    feynmanAns: 'It flags falling reserve early enough to rescue microtubule tracks before irreversible collapse.',
  },
];

const FLASHCARDS = [
  ['fc01', 'TDP-43', 'Nuclear RNA editor lost in >97% of ALS; its absence breaks STMN2 splicing.'],
  ['fc02', 'STMN2', 'Stathmin-2: protects and repairs microtubule tracks along the axon.'],
  ['fc03', 'SNPH', 'Syntaphilin: parking brake clamping mitochondria onto microtubule rails.'],
  ['fc04', 'NMJ', 'Neuromuscular junction: synapse where motor neuron activates muscle.'],
  ['fc05', 'ATP', 'Universal energy molecule; NMJ survives when ATP >= 1.50 mM and health >= 0.50.'],
  ['fc06', 'Kinesin vs Dynein', 'Kinesin walks toward the NMJ (+); dynein returns worn cargo to the soma (-).'],
  ['fc07', 'Miro1 / Ca2+', 'Calcium sensor that pauses kinesin near active synapses to focus energy supply.'],
  ['fc08', 'RIRR (ROS)', 'ROS-induced ROS release: damaged mitochondria leak exhaust that damages neighbors.'],
  ['fc09', 'Mitophagy', 'Clearance of depolarized mitochondria before they poison neighbors with ROS.'],
  ['fc10', 'Asymmetric Fission', 'Splitting a mitochondrion into one healthier daughter and one damaged half for recycling (Kleele 2021).'],
  ['fc11', 'L* Washout Shock', 'Past ~2,193 um (model units), abrupt SNPH release evicts distal batteries faster than soma replacement.'],
  ['fc12', 'MCT1 Lactate Choke', 'Without glial MCT1 lactate clearance, local axonal glycolysis loses 82.0 um of protection.'],
  ['fc13', 'Anchor vs Emergent', 'Anchors are direct input parameters; emergent targets must arise from the equations.'],
  ['fc14', 'Holm-Bonferroni', 'Multiplicity correction preventing false alarms when testing many contrasts at once.'],
];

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
  { ver: 'v7', title: 'Microscope, Discovery & Falsification', text: '60fps offscreen kymograph, zoomable Microscope, Twin Axons, Laser Sever, 1D/2D Discovery + KM + Bliss. Caught ROS cliff and falsified slow pulsed SNPH.' },
  { ver: 'v8', title: 'Mitophagy & 10/10 Rigor', text: 'Axonal mitophagy, health-conserving asymmetric fission, 4 anchors + 6 emergent (10/10), Holm/BCa contrasts, dt convergence.' },
  { ver: 'v9', title: 'Five Laws & L* Discovery', text: '1,785 matched-seed runs uncovered L* ~ 2,193 um washout shock, 0.0 um glycolytic/MCT1 rescue, fission 2x2 ROS reversal, 900 s illusion, and 2.0 mM trigger cliff.' },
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
  ['MCT1 Lactate Choke', 'lactate_clearance', 'Glial lactate export needed so glycolysis does not stall.', 'Exhaust vent for a backup generator.'],
  ['L* Washout Shock', 'axon_length', 'Past ~2,193 um, abrupt SNPH release drains distal batteries faster than soma refill.', 'Pulling back guards before backup arrives.'],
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
  [2, 'How does v8 asymmetric fission improve physical rigor?', ['It conserves mean health while segregating damage into one daughter for mitophagy.', 'It gives every daughter free bonus health forever.', 'It deletes all healthy mitochondria.'], 0, 'Twig et al. (EMBO J 2008) & Kleele et al. (Nature 2021).'],
  [3, 'Why can Dual022 worsen retraction past L* ~ 2,193 um?', ['It evicts docked distal batteries faster than soma replacements can arrive.', 'It doubles axon length instantly.', 'It removes all STMN2.'], 0, 'v9-Chase-1: -29.0 um at 2000 um flips to +46..+117 um at 2500-4000 um.'],
  [3, 'What abolished 100% of the 3500 um washout shock in v9-Chase-2?', ['Pairing Dual022 with MCT1-coupled axonal glycolysis (g=4, clr=1).', 'Turning off STMN2 completely.', 'Setting SNPH to 0.95.'], 0, 'Retraction dropped from 254.5 um to 0.0 um (15/15 survival, ATP 4.15 mM).'],
  [4, 'Why does BenchmarkStep800 show 0 allocs/tick?', ['Flat Struct-of-Arrays (SoA) slices avoid per-organelle heap objects.', 'It skips running the simulation.', 'It runs inside JavaScript.'], 0, 'SoA keeps hot loops cache-friendly and GC-free.'],
  [4, 'What does Crank-Nicolson solve in the engine?', ['Unconditionally stable PDE diffusion of ATP, PCr, stress, ROS, and Ca2+.', 'Random seed generation.', 'HTML button layout.'], 0, 'Implicit tridiagonal solves prevent numerical blow-up at large D or dt.'],
  [5, 'Which target is an INPUT ANCHOR rather than an emergent phenotype?', ['atp_diffusion (set directly to 86 um^2/s).', 'motile_fraction_healthy.', 'healthy_homeostasis_300s.'], 0, 'Anchors set inputs directly; emergent targets must arise from simulation dynamics.'],
  [5, 'Why apply Holm-Bonferroni correction in Discovery sweeps?', ['To control false alarms when testing many pairwise contrasts simultaneously.', 'To force p-values smaller.', 'To replace seeds.'], 0, 'Multiple testing inflates false positives unless adjusted.'],
  [6, 'In Twin Axons, why run Universe A and B on identical seeds?', ['To cancel out random layout luck (common random numbers).', 'To render half the pixels.', 'To skip ATP diffusion.'], 0, 'Pairing on identical seeds isolates only the intervention effect.'],
  [6, 'On a kymograph (x = position, y = time down), vertical amber lines mean:', ['Mitochondria parked stationary by SNPH.', 'Fast delivery toward the NMJ.', 'Deleted mitochondria.'], 0, 'Diagonal streaks = movement; vertical lines = parked or jammed.'],
  [7, 'In v9-H2 (asymmetric fission), when does high asymmetry raise ROS?', ['When mitophagy is knocked out (OPTN/TBK1-null, mr=0.0).', 'When mitophagy is active (mr=0.05).', 'Never.'], 0, '2x2 reversal: +0.004 without mitophagy vs -0.027 with mr=0.05 (p_holm=1.11e-24).'],
  [7, 'In v9-H5, what happened when moving the closed-loop trigger from 1.5 to 2.0 mM?', ['Mean track integrity jumped from 0.26 to 0.51 (p_holm=3.37e-5).', 'Tracks dropped to 0.00.', 'No change in tracks.'], 0, 'Pre-symptomatic intervention prevents ATP-starved repair decline.'],
];

const CHALLENGES = [
  { id: 'c1', title: '1. Freeze the Highway', goal: 'Set SNPH >= 0.85 to see vertical amber parked bars.', test: () => toy.snph >= 0.85 },
  { id: 'c2', title: '2. Open the Goldilocks Lane', goal: 'Set SNPH in [0.15, 0.35] and STMN2 >= 0.65.', test: () => toy.snph >= 0.15 && toy.snph <= 0.35 && toy.stmn2 >= 0.65 },
  { id: 'c3', title: '3. Trigger a ROS Haze', goal: 'Raise ROS >= 0.25 with Mitophagy OFF.', test: () => toy.ros >= 0.25 && !mitophagyOn },
  { id: 'c4', title: '4. Rescue with Mitophagy', goal: 'Turn Mitophagy ON while ROS >= 0.25.', test: () => toy.ros >= 0.25 && mitophagyOn },
];

// Persistent Leitner state: boxes map card/bite id -> 1 (shaky), 2 (reinforce), 3 (solid).
let store = { boxes: {}, feynman: {}, activeBite: 0 };
function loadStore() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      if (parsed && typeof parsed === 'object') {
        store.boxes = parsed.boxes || {};
        store.feynman = parsed.feynman || {};
        if (Number.isInteger(parsed.activeBite) && parsed.activeBite >= 0 && parsed.activeBite < BITES.length) {
          store.activeBite = parsed.activeBite;
        }
      }
    }
  } catch (e) { /* ignore storage errors */ }
}
function saveStore() {
  try { localStorage.setItem(STORAGE_KEY, JSON.stringify(store)); } catch (e) { /* ignore */ }
}

let mode = 'path'; // 'path' | 'review' | 'sandbox' | 'reference'
let selectedPart = 'axon';
let selectedCausal = 'mitoqc';
let mitophagyOn = true;
let predChoice = new Map();
let feynmanOpen = new Set();
let quizChoice = new Map();
let reviewFlipped = false;
let glossaryQuery = '';
const completedChallenges = new Set();
let toy = { stmn2: 0.7, snph: 0.3, ros: 0.06 };
let toyRaf = null;
let toyEntities = [];
let toyKymoRows = [];
let toyTick = 0;

function biteBox(id) { return Number(store.boxes[id]) || 0; }
function setBox(id, box) { store.boxes[id] = box; saveStore(); }

function reviewQueue() {
  const q = [];
  FLASHCARDS.forEach(([id, front, back]) => {
    const b = biteBox(id);
    if (b < 3) q.push({ id, kind: 'Card', front, back, box: b || 1 });
  });
  BITES.forEach((bit) => {
    const b = biteBox(bit.id);
    if (b === 1 || b === 2) {
      q.push({ id: bit.id, kind: 'Bite ' + bit.num, front: bit.feynmanQ, back: bit.feynmanAns, box: b });
    }
  });
  QUIZ.forEach((item, qi) => {
    const id = 'qz' + qi;
    const b = biteBox(id);
    if (b === 1 || b === 2) {
      q.push({ id, kind: 'Exam Q' + (qi + 1), front: item[1], back: item[2][item[3]] + ' - ' + item[4], box: b });
    }
  });
  q.sort((a, b) => a.box - b.box);
  return q;
}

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
  checkChallenges();
}

function checkChallenges() {
  let changed = false;
  CHALLENGES.forEach((c) => {
    if (!completedChallenges.has(c.id) && c.test()) {
      completedChallenges.add(c.id);
      changed = true;
    }
  });
  if (changed && mode === 'sandbox') {
    CHALLENGES.forEach((c) => {
      const el = document.querySelector('[data-challenge-id="' + c.id + '"]');
      if (el && completedChallenges.has(c.id)) {
        el.classList.add('is-done');
        const st = el.querySelector('.ch-badge');
        if (st) st.textContent = 'DONE';
      }
    });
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
    if (root && !root.hidden && mode === 'sandbox' && state.tab === 'guide' && state.guide === 'academy') {
      stepToy();
      drawToyCanvas();
    }
    toyRaf = requestAnimationFrame(frame);
  };
  toyRaf = requestAnimationFrame(frame);
}

function svgEl(tag, attrs, text) {
  const n = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [k, v] of Object.entries(attrs || {})) n.setAttribute(k, String(v));
  if (text !== undefined) n.textContent = String(text);
  return n;
}

function buildMiniDiagram(kind) {
  const svg = svgEl('svg', { viewBox: '0 0 360 110', class: 'academy-mini-svg', 'aria-hidden': 'true' });
  const bg = '#0f172a';
  svg.appendChild(svgEl('rect', { x: 0, y: 0, width: 360, height: 110, rx: 10, fill: bg }));
  if (kind === 'cable' || kind === 'motors') {
    svg.appendChild(svgEl('rect', { x: 14, y: 24, width: 48, height: 62, rx: 8, fill: '#1e293b', stroke: '#56b4e9' }));
    svg.appendChild(svgEl('text', { x: 38, y: 59, 'text-anchor': 'middle', fill: '#e2e8f0', 'font-size': 10 }, 'SOMA'));
    svg.appendChild(svgEl('rect', { x: 298, y: 24, width: 48, height: 62, rx: 8, fill: '#1e293b', stroke: '#46c99a' }));
    svg.appendChild(svgEl('text', { x: 322, y: 59, 'text-anchor': 'middle', fill: '#e2e8f0', 'font-size': 10 }, 'NMJ'));
    [40, 55, 70].forEach((y) => svg.appendChild(svgEl('line', { x1: 62, y1: y, x2: 298, y2: y, stroke: '#475569', 'stroke-width': 2 })));
    svg.appendChild(svgEl('rect', { x: 108, y: 34, width: 28, height: 12, rx: 5, fill: '#46c99a' }));
    svg.appendChild(svgEl('text', { x: 122, y: 26, 'text-anchor': 'middle', fill: '#46c99a', 'font-size': 9 }, 'Kinesin ->'));
    svg.appendChild(svgEl('rect', { x: 215, y: 64, width: 28, height: 12, rx: 5, fill: '#56b4e9' }));
    svg.appendChild(svgEl('text', { x: 229, y: 92, 'text-anchor': 'middle', fill: '#56b4e9', 'font-size': 9 }, '<- Dynein'));
    if (kind === 'motors') {
      svg.appendChild(svgEl('rect', { x: 165, y: 49, width: 28, height: 12, rx: 5, fill: '#e69f00' }));
      svg.appendChild(svgEl('text', { x: 179, y: 43, 'text-anchor': 'middle', fill: '#e69f00', 'font-size': 9 }, 'SNPH'));
    }
  } else if (kind === 'splicing') {
    [['DNA', 22, '#56b4e9'], ['RNA', 102, '#e69f00'], ['STMN2', 188, '#46c99a'], ['Rails', 274, '#e2e8f0']].forEach(([lbl, x, col], i) => {
      svg.appendChild(svgEl('rect', { x, y: 34, width: 64, height: 38, rx: 8, fill: '#1e293b', stroke: col }));
      svg.appendChild(svgEl('text', { x: x + 32, y: 57, 'text-anchor': 'middle', fill: col, 'font-size': 11, 'font-weight': 700 }, lbl));
      if (i < 3) svg.appendChild(svgEl('text', { x: x + 72, y: 57, 'text-anchor': 'middle', fill: '#94a3b8', 'font-size': 14 }, '>'));
    });
    svg.appendChild(svgEl('text', { x: 134, y: 90, 'text-anchor': 'middle', fill: '#df6b55', 'font-size': 10 }, 'TDP-43 lost -> broken draft'));
  } else if (kind === 'kymo') {
    svg.appendChild(svgEl('rect', { x: 24, y: 14, width: 312, height: 78, fill: '#111827', stroke: '#475569' }));
    svg.appendChild(svgEl('line', { x1: 50, y1: 18, x2: 190, y2: 88, stroke: '#46c99a', 'stroke-width': 3 }));
    svg.appendChild(svgEl('line', { x1: 270, y1: 18, x2: 155, y2: 88, stroke: '#56b4e9', 'stroke-width': 3 }));
    svg.appendChild(svgEl('line', { x1: 220, y1: 18, x2: 220, y2: 88, stroke: '#e69f00', 'stroke-width': 4 }));
    svg.appendChild(svgEl('text', { x: 180, y: 104, 'text-anchor': 'middle', fill: '#94a3b8', 'font-size': 10 }, 'Diagonal = moving • Vertical amber = parked'));
  } else if (kind === 'goldilocks') {
    svg.appendChild(svgEl('path', { d: 'M 36 82 Q 112 10 180 42 T 326 88', fill: 'none', stroke: '#46c99a', 'stroke-width': 3 }));
    svg.appendChild(svgEl('circle', { cx: 112, cy: 33, r: 6, fill: '#e69f00' }));
    svg.appendChild(svgEl('text', { x: 112, y: 20, 'text-anchor': 'middle', fill: '#e69f00', 'font-size': 10 }, '0.22 best'));
    svg.appendChild(svgEl('text', { x: 40, y: 98, fill: '#94a3b8', 'font-size': 9 }, '0.02 KO'));
    svg.appendChild(svgEl('text', { x: 292, y: 98, fill: '#df6b55', 'font-size': 9 }, '0.95 locked'));
  } else if (kind === 'lstar') {
    svg.appendChild(svgEl('line', { x1: 30, y1: 56, x2: 330, y2: 56, stroke: '#94a3b8', 'stroke-width': 1 }));
    svg.appendChild(svgEl('rect', { x: 55, y: 56, width: 42, height: 22, rx: 3, fill: '#46c99a' }));
    svg.appendChild(svgEl('rect', { x: 120, y: 36, width: 42, height: 20, rx: 3, fill: '#df6b55' }));
    svg.appendChild(svgEl('rect', { x: 185, y: 18, width: 42, height: 38, rx: 3, fill: '#df6b55' }));
    svg.appendChild(svgEl('rect', { x: 265, y: 56, width: 48, height: 4, rx: 2, fill: '#56b4e9' }));
    svg.appendChild(svgEl('text', { x: 76, y: 94, 'text-anchor': 'middle', fill: '#46c99a', 'font-size': 9 }, '2mm ok'));
    svg.appendChild(svgEl('text', { x: 175, y: 94, 'text-anchor': 'middle', fill: '#df6b55', 'font-size': 9 }, '2.5-3.5mm shock'));
    svg.appendChild(svgEl('text', { x: 289, y: 94, 'text-anchor': 'middle', fill: '#56b4e9', 'font-size': 9 }, '+Glyc 0um'));
  } else if (kind === 'illusion') {
    svg.appendChild(svgEl('rect', { x: 36, y: 32, width: 120, height: 50, rx: 8, fill: '#1e293b', stroke: '#46c99a' }));
    svg.appendChild(svgEl('text', { x: 96, y: 54, 'text-anchor': 'middle', fill: '#46c99a', 'font-size': 11, 'font-weight': 700 }, 'Health 0.47'));
    svg.appendChild(svgEl('text', { x: 96, y: 70, 'text-anchor': 'middle', fill: '#94a3b8', 'font-size': 9 }, 'Looks spotless'));
    svg.appendChild(svgEl('rect', { x: 204, y: 32, width: 120, height: 50, rx: 8, fill: '#1e293b', stroke: '#df6b55' }));
    svg.appendChild(svgEl('text', { x: 264, y: 54, 'text-anchor': 'middle', fill: '#df6b55', 'font-size': 11, 'font-weight': 700 }, 'Count 187'));
    svg.appendChild(svgEl('text', { x: 264, y: 70, 'text-anchor': 'middle', fill: '#94a3b8', 'font-size': 9 }, '-79% fleet gone'));
  } else if (kind === 'window') {
    svg.appendChild(svgEl('polyline', { fill: 'none', stroke: '#46c99a', 'stroke-width': 3, points: '35,84 105,78 165,58 220,30 325,24' }));
    svg.appendChild(svgEl('line', { x1: 140, y1: 14, x2: 140, y2: 92, stroke: '#df6b55', 'stroke-dasharray': '4,3' }));
    svg.appendChild(svgEl('text', { x: 140, y: 103, 'text-anchor': 'middle', fill: '#df6b55', 'font-size': 9 }, '1.5 mM clinical'));
    svg.appendChild(svgEl('text', { x: 245, y: 20, fill: '#46c99a', 'font-size': 9 }, '2.0-2.5 mM saves rails'));
  } else {
    svg.appendChild(svgEl('rect', { x: 40, y: 28, width: 118, height: 52, rx: 8, fill: '#1e293b', stroke: '#56b4e9' }));
    svg.appendChild(svgEl('text', { x: 99, y: 58, 'text-anchor': 'middle', fill: '#56b4e9', 'font-size': 11 }, kind === 'anchor' ? '4 Anchors' : (kind === 'jam' ? 'Parked' : (kind === 'ros' ? 'ROS Leak' : 'Same Seed A'))));
    svg.appendChild(svgEl('rect', { x: 202, y: 28, width: 118, height: 52, rx: 8, fill: '#1e293b', stroke: '#df6b55' }));
    svg.appendChild(svgEl('text', { x: 261, y: 58, 'text-anchor': 'middle', fill: '#df6b55', 'font-size': 11 }, kind === 'anchor' ? '6 Emergent' : (kind === 'jam' ? 'True Jam' : (kind === 'ros' ? 'Mitophagy' : 'Same Seed B'))));
  }
  return svg;
}

function showCoach(coach) {
  const panel = $('live-coach');
  const title = $('coach-title');
  const list = $('coach-steps');
  if (!panel || !title || !list) return;
  title.textContent = coach.title;
  list.textContent = '';
  coach.steps.forEach((step) => {
    const li = document.createElement('li');
    const lbl = document.createElement('label');
    const chk = document.createElement('input');
    chk.type = 'checkbox';
    lbl.append(chk, document.createTextNode(' ' + step));
    li.appendChild(lbl);
    list.appendChild(li);
  });
  panel.hidden = false;
}

async function launchWithCoach(coach) {
  try {
    if (coach.twin) {
      hooks.selectTab('live');
      const tp = $('twin-panel');
      if (tp) tp.hidden = false;
      const view = await postJSON('/api/twin/start', {
        preset_a: 'stmn2-loss-snph-release', preset_b: 'dual-rescue', seed: 7, speed: 8,
      });
      hooks.applyTwinState(view);
      showCoach(coach);
      setStatus('live-state', 'Twin Axons loaded: Release vs Dual rescue (seed 7).', 'ok');
      return;
    }
    if (coach.micro) {
      hooks.selectTab('live');
      const mp = $('microscope-panel');
      if (mp) mp.open = true;
      hooks.refreshMicroscope(true);
      showCoach(coach);
      setStatus('live-state', 'Microscope ready. Press Play when you want to watch ROS and Ca2+ evolve.', 'ok');
      return;
    }
    const res = await postJSON('/api/presets/' + encodeURIComponent(coach.preset), {});
    await postJSON('/api/control', { action: 'pause' });
    if (res.values) state.values = res.values;
    if (res.status) hooks.applyStatus({ ...res.status, playing: false });
    hooks.syncQuickControls();
    hooks.renderCalibration();
    hooks.selectTab('live');
    showCoach(coach);
    setStatus('live-state', 'Loaded ' + coach.preset + ' (paused). Follow the 3 steps above and press Play.', 'ok');
  } catch (e) {
    setStatus('academy-status', 'Could not launch live coach: ' + (e.message || e), 'error');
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
    const a = nodeMap.get(from), b = nodeMap.get(to);
    const active = from === selectedCausal || to === selectedCausal;
    svg.appendChild(svgEl('line', {
      x1: a.x + 52, y1: a.y + 20, x2: b.x + 52, y2: b.y + 20,
      stroke: active ? '#46c99a' : '#64748b', 'stroke-width': active ? 2.8 : 1.3, opacity: active ? 1 : 0.35,
    }));
  });
  CAUSAL_NODES.forEach((n) => {
    const g = svgEl('g', { class: 'academy-node', 'data-causal-node': n.id });
    const active = n.id === selectedCausal;
    g.append(
      svgEl('rect', { x: n.x, y: n.y, width: 104, height: 40, rx: 8, fill: active ? '#0f766e' : '#1e293b', stroke: active ? '#46c99a' : '#64748b', 'stroke-width': active ? 2.5 : 1 }),
      svgEl('text', { x: n.x + 52, y: n.y + 24, 'text-anchor': 'middle', fill: '#f8fafc', 'font-size': 11, 'font-family': 'ui-monospace, monospace' }, n.label)
    );
    g.addEventListener('click', () => onSelect(n.id));
    svg.appendChild(g);
  });
  wrap.appendChild(svg);
  return wrap;
}

function renderPath(shell) {
  const cur = BITES[store.activeBite] || BITES[0];
  const strip = document.createElement('div');
  strip.className = 'academy-steps academy-bite-strip';
  BITES.forEach((b, i) => {
    const box = biteBox(b.id);
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.dataset.biteIdx = String(i);
    btn.className = 'academy-step' + (i === store.activeBite ? ' is-active' : '') + (box === 3 ? ' is-done' : (box === 1 ? ' is-shaky' : ''));
    const num = document.createElement('span');
    num.className = 'academy-step-num';
    num.textContent = b.num + (box === 3 ? ' solid' : (box === 1 ? ' review' : ''));
    const ttl = document.createElement('span');
    ttl.textContent = b.title.split('(')[0].trim();
    btn.append(num, ttl);
    btn.addEventListener('click', () => { store.activeBite = i; saveStore(); renderAcademy(); });
    strip.appendChild(btn);
  });
  shell.appendChild(strip);

  const card = document.createElement('div');
  card.className = 'panel academy-bite-card';
  const stageTag = document.createElement('div');
  stageTag.className = 'hint mono';
  stageTag.textContent = STAGES[cur.stage] + '  |  Bite ' + cur.num + ' / ' + BITES.length;
  const h = document.createElement('h3');
  h.textContent = cur.title;
  card.append(stageTag, h);

  const topGrid = document.createElement('div');
  topGrid.className = 'academy-bite-grid';
  const left = document.createElement('div');
  const hook = document.createElement('div');
  hook.className = 'academy-analogy';
  hook.textContent = 'Everyday picture: ' + cur.hook;
  const bio = document.createElement('p');
  bio.textContent = cur.bio;
  const sim = document.createElement('div');
  sim.className = 'academy-callout';
  sim.textContent = 'In this lab: ' + cur.sim;
  left.append(hook, bio, sim);
  topGrid.append(left, buildMiniDiagram(cur.diagram));
  card.appendChild(topGrid);

  // Predict Before You Peek
  const pred = document.createElement('div');
  pred.className = 'academy-quiz-item';
  const pq = document.createElement('p');
  pq.className = 'academy-quiz-q';
  pq.textContent = 'Predict first: ' + cur.predQ;
  const pOpts = document.createElement('div');
  pOpts.className = 'academy-quiz-opts';
  const picked = predChoice.get(cur.id);
  cur.predOpts.forEach((opt, oi) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'academy-opt' + (picked != null ? (oi === cur.predAns ? ' is-correct' : (oi === picked ? ' is-wrong' : '')) : '');
    b.textContent = opt;
    if (picked != null) b.disabled = true;
    b.addEventListener('click', () => {
      predChoice.set(cur.id, oi);
      if (oi !== cur.predAns) setBox(cur.id, 1);
      renderAcademy();
    });
    pOpts.appendChild(b);
  });
  pred.append(pq, pOpts);
  if (picked != null) {
    const ex = document.createElement('p');
    ex.className = 'academy-explain';
    ex.textContent = (picked === cur.predAns ? 'Right instinct. ' : 'Good catch to test! (Added to Spaced Review.) ') + cur.predExp;
    pred.appendChild(ex);
  }
  card.appendChild(pred);

  // Feynman 1-Line Check
  const fey = document.createElement('div');
  fey.className = 'academy-feynman';
  const fq = document.createElement('label');
  fq.setAttribute('for', 'feynman-input');
  fq.innerHTML = '';
  fq.textContent = 'Explain it in 1 plain sentence: ' + cur.feynmanQ;
  const fi = document.createElement('textarea');
  fi.id = 'feynman-input';
  fi.rows = 2;
  fi.placeholder = 'Write your own simple explanation (or say it out loud)...';
  fi.value = store.feynman[cur.id] || '';
  fi.addEventListener('input', () => { store.feynman[cur.id] = fi.value; saveStore(); });
  const fRow = document.createElement('div');
  fRow.className = 'btnrow';
  const peek = document.createElement('button');
  peek.type = 'button';
  peek.id = 'btn-feynman-peek';
  peek.className = 'btn btn-compact';
  const isOpen = feynmanOpen.has(cur.id);
  peek.textContent = isOpen ? 'Hide model answer' : 'Compare with model answer';
  peek.addEventListener('click', () => {
    if (feynmanOpen.has(cur.id)) feynmanOpen.delete(cur.id);
    else feynmanOpen.add(cur.id);
    renderAcademy();
  });
  const shaky = document.createElement('button');
  shaky.type = 'button';
  shaky.id = 'btn-mark-shaky';
  shaky.className = 'btn btn-compact';
  shaky.textContent = 'Still shaky (review)';
  shaky.addEventListener('click', () => {
    setBox(cur.id, 1);
    setStatus('academy-status', 'Added Bite ' + cur.num + ' to Spaced Review.', null);
    renderAcademy();
  });
  const solid = document.createElement('button');
  solid.type = 'button';
  solid.id = 'btn-mark-solid';
  solid.className = 'btn btn-compact primary';
  solid.textContent = 'Got it (solid)';
  solid.addEventListener('click', () => {
    setBox(cur.id, 3);
    if (store.activeBite < BITES.length - 1) store.activeBite++;
    saveStore();
    renderAcademy();
  });
  fRow.append(peek, shaky, solid);
  fey.append(fq, fi, fRow);
  if (isOpen) {
    const ans = document.createElement('p');
    ans.className = 'academy-explain';
    ans.id = 'feynman-model';
    ans.textContent = 'Model answer: ' + cur.feynmanAns;
    fey.appendChild(ans);
  }
  card.appendChild(fey);

  const nav = document.createElement('div');
  nav.className = 'academy-nav';
  const prev = document.createElement('button');
  prev.type = 'button'; prev.className = 'btn btn-compact'; prev.textContent = 'Previous bite';
  prev.disabled = store.activeBite === 0;
  prev.addEventListener('click', () => { store.activeBite--; saveStore(); renderAcademy(); });
  const mid = document.createElement('div');
  if (cur.coach) {
    const go = document.createElement('button');
    go.type = 'button';
    go.id = 'btn-try-coach';
    go.className = 'btn btn-compact primary';
    go.textContent = 'Try Live with Coach';
    go.addEventListener('click', () => launchWithCoach(cur.coach));
    mid.appendChild(go);
  }
  const next = document.createElement('button');
  next.type = 'button'; next.className = 'btn btn-compact';
  next.textContent = store.activeBite === BITES.length - 1 ? 'Open Spaced Review' : 'Next bite';
  next.addEventListener('click', () => {
    if (store.activeBite < BITES.length - 1) { store.activeBite++; saveStore(); }
    else mode = 'review';
    renderAcademy();
  });
  nav.append(prev, mid, next);
  card.appendChild(nav);
  shell.appendChild(card);
}

function renderReview(shell) {
  const queue = reviewQueue();
  const b1 = queue.filter((x) => x.box === 1).length;
  const b2 = queue.filter((x) => x.box === 2).length;
  const b3 = Object.values(store.boxes).filter((v) => v === 3).length;

  const panel = document.createElement('div');
  panel.className = 'panel';
  const head = document.createElement('div');
  head.className = 'panel-head';
  const h = document.createElement('h3');
  h.textContent = 'Spaced Active-Recall Queue (Leitner Boxes)';
  const stats = document.createElement('span');
  stats.className = 'mono hint';
  stats.textContent = 'Box 1 (now): ' + b1 + ' | Box 2 (soon): ' + b2 + ' | Box 3 (solid): ' + b3;
  head.append(h, stats);
  panel.appendChild(head);

  if (!queue.length) {
    const empty = document.createElement('p');
    empty.className = 'academy-callout';
    empty.textContent = 'All caught up! Every flashcard and missed bite is marked solid in Box 3.';
    panel.appendChild(empty);
    shell.appendChild(panel);
    return;
  }

  const item = queue[0];
  const card = document.createElement('div');
  card.className = 'academy-review-card';
  const meta = document.createElement('div');
  meta.className = 'mono hint';
  meta.textContent = item.kind + ' • Box ' + item.box + ' • ' + queue.length + ' remaining';
  const front = document.createElement('h3');
  front.textContent = item.front;
  card.append(meta, front);
  if (reviewFlipped) {
    const back = document.createElement('p');
    back.className = 'academy-explain';
    back.textContent = item.back;
    const row = document.createElement('div');
    row.className = 'btnrow';
    const again = document.createElement('button');
    again.type = 'button'; again.className = 'btn btn-compact';
    again.textContent = 'Still shaky (keep in Box 1)';
    again.addEventListener('click', () => { setBox(item.id, 1); reviewFlipped = false; renderAcademy(); });
    const good = document.createElement('button');
    good.type = 'button'; good.className = 'btn btn-compact primary';
    good.textContent = item.box === 1 ? 'Got it (move to Box 2)' : 'Got it (mark solid!)';
    good.addEventListener('click', () => { setBox(item.id, item.box === 1 ? 2 : 3); reviewFlipped = false; renderAcademy(); });
    row.append(again, good);
    card.append(back, row);
  } else {
    const flip = document.createElement('button');
    flip.type = 'button'; flip.id = 'btn-review-flip'; flip.className = 'btn primary';
    flip.textContent = 'Reveal answer';
    flip.addEventListener('click', () => { reviewFlipped = true; renderAcademy(); });
    card.appendChild(flip);
  }
  panel.appendChild(card);
  shell.appendChild(panel);
}

function renderSandbox(shell) {
  const sand = document.createElement('div');
  sand.className = 'panel';
  const sh = document.createElement('div');
  sh.className = 'panel-head';
  const stitle = document.createElement('h3');
  stitle.textContent = 'Interactive Mini-Axon, Mitophagy & Break-It Challenges';
  const rst = document.createElement('button');
  rst.type = 'button'; rst.className = 'btn btn-compact'; rst.textContent = 'Reset sandbox';
  rst.addEventListener('click', () => { resetToy(); drawToyCanvas(); });
  sh.append(stitle, rst);
  sand.appendChild(sh);

  const cg = document.createElement('div');
  cg.className = 'academy-challenge-grid';
  CHALLENGES.forEach((c) => {
    const done = completedChallenges.has(c.id);
    const box = document.createElement('div');
    box.className = 'academy-tl-card' + (done ? ' is-done' : '');
    box.dataset.challengeId = c.id;
    const top = document.createElement('div');
    top.style.display = 'flex'; top.style.justifyContent = 'space-between'; top.style.gap = '6px';
    const ttl = document.createElement('strong'); ttl.textContent = c.title;
    const badge = document.createElement('span'); badge.className = 'mono hint ch-badge'; badge.textContent = done ? 'DONE' : 'TRY';
    top.append(ttl, badge);
    const goal = document.createElement('div'); goal.className = 'hint'; goal.textContent = c.goal;
    box.append(top, goal);
    cg.appendChild(box);
  });
  sand.appendChild(cg);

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
    inp.id = 'academy-toy-' + k;
    inp.type = 'range'; inp.min = String(min); inp.max = String(max); inp.step = String(step); inp.value = String(toy[k]);
    inp.addEventListener('input', () => {
      toy[k] = Number(inp.value);
      sp.textContent = label + ': ' + toy[k].toFixed(2);
      checkChallenges();
    });
    lbl.append(sp, inp);
    controls.appendChild(lbl);
  });
  const toggleRow = document.createElement('div');
  toggleRow.className = 'academy-toggle-row';
  const mqLabel = document.createElement('label');
  const mqChk = document.createElement('input');
  mqChk.type = 'checkbox'; mqChk.id = 'academy-mitoqc-toggle'; mqChk.checked = mitophagyOn;
  mqChk.addEventListener('change', () => { mitophagyOn = mqChk.checked; checkChallenges(); drawToyCanvas(); });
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
  partOut.className = 'hint'; partOut.id = 'academy-part-info'; partOut.textContent = PART_INFO[selectedPart];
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
}

function renderReference(shell) {
  const loopPanel = document.createElement('div');
  loopPanel.className = 'panel';
  const lh = document.createElement('h3'); lh.textContent = 'Interactive 8-Node Causal Feedback Map';
  const svgEl = buildCausalSVG((id) => { selectedCausal = id; renderAcademy(); });
  const info = document.createElement('p'); info.className = 'hint'; info.id = 'academy-causal-info';
  const cur = CAUSAL_NODES.find((n) => n.id === selectedCausal);
  const links = CAUSAL_EDGES.filter(([f, t]) => f === selectedCausal || t === selectedCausal).map(([f, t, lbl]) => f + ' -> ' + t + ' (' + lbl + ')').join(' | ');
  info.textContent = cur.label + ': ' + cur.desc + ' Links: ' + links;
  loopPanel.append(lh, svgEl, info);
  shell.appendChild(loopPanel);

  const tlPanel = document.createElement('div');
  tlPanel.className = 'panel';
  const th = document.createElement('h3'); th.textContent = 'Model Evolution (v1 to v9)';
  const tl = document.createElement('div'); tl.className = 'academy-timeline';
  TIMELINE.forEach((item) => {
    const card = document.createElement('div'); card.className = 'academy-tl-card';
    const v = document.createElement('div'); v.className = 'mono hint'; v.textContent = item.ver;
    const t = document.createElement('strong'); t.textContent = item.title;
    const p = document.createElement('div'); p.textContent = item.text;
    card.append(v, t, p); tl.appendChild(card);
  });
  tlPanel.append(th, tl);
  shell.appendChild(tlPanel);

  const gPanel = document.createElement('div');
  gPanel.className = 'panel'; gPanel.id = 'academy-glossary';
  const gh = document.createElement('div'); gh.className = 'panel-head';
  const gt = document.createElement('h3'); gt.textContent = 'Plain-English Glossary (30 terms)';
  const gi = document.createElement('input');
  gi.type = 'search'; gi.id = 'academy-glossary-search';
  gi.placeholder = 'Filter terms (e.g. MCT1, L*, SNPH, Holm)';
  gi.setAttribute('aria-label', 'Filter glossary terms');
  gi.value = glossaryQuery;
  gh.append(gt, gi);
  gPanel.appendChild(gh);
  const gGrid = document.createElement('div'); gGrid.className = 'academy-glossary-grid';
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
      card.append(st, ky, df, an); gGrid.appendChild(card);
    });
  };
  gi.addEventListener('input', () => { glossaryQuery = gi.value; fillGlossary(); });
  fillGlossary();
  gPanel.appendChild(gGrid);
  shell.appendChild(gPanel);

  const qPanel = document.createElement('div');
  qPanel.className = 'panel';
  const qh = document.createElement('div'); qh.className = 'panel-head';
  const qt = document.createElement('h3'); qt.textContent = '16-Question Mastery Exam (missed items feed Spaced Review)';
  const qr = document.createElement('button'); qr.type = 'button'; qr.className = 'btn btn-compact'; qr.textContent = 'Retry exam';
  qr.addEventListener('click', () => { quizChoice.clear(); renderAcademy(); });
  qh.append(qt, qr); qPanel.appendChild(qh);
  QUIZ.forEach((item, qi) => {
    const wrap = document.createElement('div'); wrap.className = 'academy-quiz-item';
    const qText = document.createElement('p'); qText.className = 'academy-quiz-q';
    qText.textContent = 'Q' + (qi + 1) + ': ' + item[1];
    const opts = document.createElement('div'); opts.className = 'academy-quiz-opts';
    const picked = quizChoice.get(qi);
    item[2].forEach((opt, oi) => {
      const b = document.createElement('button'); b.type = 'button'; b.className = 'academy-opt';
      if (picked != null) {
        b.disabled = true;
        if (oi === item[3]) b.classList.add('is-correct');
        else if (oi === picked) b.classList.add('is-wrong');
      }
      b.textContent = opt;
      b.addEventListener('click', () => {
        quizChoice.set(qi, oi);
        setBox('qz' + qi, oi === item[3] ? 3 : 1);
        renderAcademy();
      });
      opts.appendChild(b);
    });
    wrap.append(qText, opts);
    if (picked != null) {
      const ex = document.createElement('p'); ex.className = 'academy-explain';
      ex.textContent = (picked === item[3] ? 'Correct. ' : 'Added to Spaced Review. ') + item[4];
      wrap.appendChild(ex);
    }
    qPanel.appendChild(wrap);
  });
  shell.appendChild(qPanel);
}

function renderAcademy() {
  const root = $('academy-root');
  if (!root) return;
  root.textContent = '';

  const shell = document.createElement('div');
  shell.className = 'academy-shell';

  const solidBites = BITES.filter((b) => biteBox(b.id) === 3).length;
  const dueCount = reviewQueue().length;

  const hero = document.createElement('div');
  hero.className = 'panel academy-hero';
  const ht = document.createElement('div');
  const h2 = document.createElement('h2');
  h2.textContent = 'ALS Learning Studio';
  const hp = document.createElement('p');
  hp.className = 'hint';
  hp.textContent = 'One bite at a time: concrete picture first, predict before you peek, explain in 1 line, then watch it live with a step-by-step coach.';
  ht.append(h2, hp);
  const sb = document.createElement('div');
  sb.className = 'academy-score-box';
  const prog = document.createElement('progress');
  prog.max = BITES.length; prog.value = solidBites;
  const sl = document.createElement('span');
  sl.className = 'mono hint'; sl.id = 'academy-score';
  sl.textContent = solidBites + '/' + BITES.length + ' solid • ' + dueCount + ' due';
  const rstBtn = document.createElement('button');
  rstBtn.type = 'button'; rstBtn.className = 'btn btn-compact'; rstBtn.textContent = 'Reset progress';
  rstBtn.addEventListener('click', () => {
    store = { boxes: {}, feynman: {}, activeBite: 0 };
    predChoice.clear(); feynmanOpen.clear(); quizChoice.clear(); saveStore(); renderAcademy();
  });
  sb.append(prog, sl, rstBtn);
  hero.append(ht, sb);
  shell.appendChild(hero);

  const stLine = document.createElement('p');
  stLine.className = 'status-line'; stLine.id = 'academy-status'; stLine.setAttribute('aria-live', 'polite');
  shell.appendChild(stLine);

  const modeBar = document.createElement('div');
  modeBar.className = 'academy-mode-bar';
  [
    ['path', 'Guided Path (12 bites)'],
    ['review', 'Spaced Review (' + dueCount + ' due)'],
    ['sandbox', 'Sandbox Challenges'],
    ['reference', 'Reference & Exam'],
  ].forEach(([key, label]) => {
    const b = document.createElement('button');
    b.type = 'button'; b.className = 'chip' + (mode === key ? ' is-active' : '');
    b.dataset.academyMode = key;
    b.setAttribute('aria-pressed', mode === key ? 'true' : 'false');
    b.textContent = label;
    b.addEventListener('click', () => { mode = key; reviewFlipped = false; renderAcademy(); });
    modeBar.appendChild(b);
  });
  shell.appendChild(modeBar);

  if (mode === 'path') renderPath(shell);
  else if (mode === 'review') renderReview(shell);
  else if (mode === 'sandbox') renderSandbox(shell);
  else renderReference(shell);

  root.appendChild(shell);
  if (mode === 'sandbox') drawToyCanvas();
}

export function initAcademy() {
  loadStore();
  resetToy();
  renderAcademy();
  startToyLoop();
  const themeBtn = $('btn-theme');
  if (themeBtn) themeBtn.addEventListener('click', () => setTimeout(drawToyCanvas, 20));
  const cPlay = $('coach-play');
  if (cPlay) cPlay.addEventListener('click', () => { const bp = $('btn-play'); if (bp) bp.click(); });
  const cBack = $('coach-back');
  if (cBack) cBack.addEventListener('click', () => openAcademy());
  const cClose = $('coach-close');
  if (cClose) cClose.addEventListener('click', () => { const p = $('live-coach'); if (p) p.hidden = true; });
}

export function openAcademy() {
  hooks.selectTab('guide');
  if (hooks.applyGuideGroup) hooks.applyGuideGroup('academy');
  if (mode === 'sandbox') drawToyCanvas();
}

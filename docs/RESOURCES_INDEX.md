# Orchestra Resources Index

Generated from `registries/resources.json`, `registries/skills.json`, and `registries/routing.json`. Do not edit by hand; run `node runtime/tools/build-resource-index.mjs`.

Use this directory to discover vetted skills, CLI analyzers, UI/3D/icon/motion galleries, Obsidian tools, voice/video generators, mobile harnesses, and quarantined packs without dumping raw JSON into your context window.

- **Canonical skills:** 114 ([details](skills.md))
- **Routing jobs:** 42 ([route table](ROUTING.md))
- **Cataloged resources:** 290 (CURATED_OPTIONAL: 60, REJECTED: 26, BOOKMARK: 58, ACTIVE: 98, REFERENCE: 41, PROJECT_ONLY: 2, PURCHASE_PENDING: 1, CATALOG: 2, EXPERIMENTAL: 1, PRIVILEGED: 1)

## How Agents Use This Index

1. Let `ow-conductor` match the job in `docs/ROUTING.md` before loading any extra tool.
2. Check `ACTIVE` or `CURATED_OPTIONAL` items first; keep `PROJECT_ONLY` / `on_demand_cli` scoped strictly to the target project.
3. Consult `BOOKMARK` / `REFERENCE` inspiration links during research and `DESIGN.md` synthesis; never copy assets or brand identities verbatim.
4. Respect `REJECTED` entries — never install second conductors or global skill dumps.

## Obsidian & Knowledge Brain (8)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [json-canvas](https://github.com/obsidianmd/obsidian-skills/tree/main/skills/json-canvas) | ACTIVE | MIT | Generate valid .canvas spatial architecture diagrams and project boards inside Obsidian | Mermaid code diagrams in README or HTML/SVG architecture charts |
| [obsidian-bases](https://github.com/obsidianmd/obsidian-skills/tree/main/skills/obsidian-bases) | ACTIVE | MIT | Create filterable table/card dashboards over project notes inside Obsidian using .base syntax | plain prose Markdown notes that need no structured view |
| [obsidian-cli](https://github.com/obsidianmd/obsidian-skills/tree/main/skills/obsidian-cli) | ACTIVE | MIT | Automate live Obsidian vault read/search/property operations via CLI without corrupting wikilinks | no Obsidian vault or Obsidian app CLI present |
| [obsidian-skills](https://github.com/obsidianmd/obsidian-skills) | ACTIVE | MIT | Structured second-brain vault automation using official Obsidian CLI, Bases, and JSON Canvas formats | pure code edits with no vault or knowledge-base deliverable |
| [github-gitignore](https://github.com/github/gitignore) | REFERENCE | CC0-1.0 | Prevent accidental commits of build artifacts, keys, OS files, and virtualenvs in new projects | existing repos with healthy .gitignore files |
| [kepano-obsidian-skills](https://github.com/kepano/obsidian-skills) | REFERENCE | MIT | Track upstream Obsidian author best practices for agentic vault workflows | duplicating skills already vendored in skills/obsidian-* |
| [obsidian-templates](https://github.com/groepl/Obsidian-Templates) | BOOKMARK | see-upstream | Browse proven Obsidian note properties and Templater layouts when expanding a vault | routine Orchestra coding tasks |
| [obsidian-wiki](https://github.com/Ar9av/obsidian-wiki) | BOOKMARK | see-upstream | Organize an interconnected project wiki inside an Obsidian vault | single-file code changes |

## Frontend Design, UI Systems & Inspiration Galleries (50)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [archives-design](https://archives.design) | ACTIVE | site-terms | editorial design | standard dashboard |
| [awesome-design-md](https://github.com/VoltAgent/awesome-design-md) | ACTIVE | MIT | drafting DESIGN.md | installing as global active skill |
| [awwwards](https://www.awwwards.com/) | ACTIVE | site-terms | premium visual quality | basic admin screens |
| [cari-institute](https://cari.institute/) | ACTIVE | site-terms | defining custom design language | cookie-cutter corporate templates |
| [geist-font](https://vercel.com/font) | ACTIVE | SIL Open Font License 1.1 | modern technical UI | heritage serif editorial branding |
| [geist-mono-font](https://vercel.com/font) | ACTIVE | SIL Open Font License 1.1 | data tables | marketing headlines |
| [godly-design](https://godly.design/) | ACTIVE | site-terms | high-visual design research | pure backend tasks |
| [jiro-design](https://jiro.design/) | ACTIVE | site-terms | high-visual design phase | backend tasks |
| [land-book](https://land-book.com/) | ACTIVE | site-terms | landing page visual research | backend tasks |
| [letterform-archive](https://letterformarchive.org) | ACTIVE | site-terms | editorial typography | generic sans-serif system defaults |
| [siteinspire](https://www.siteinspire.com/) | ACTIVE | site-terms | creative web direction | backend tasks |
| [taste-design](https://github.com/Leonxlnx/taste-skill) | ACTIVE | Apache-2.0 | visual design lock | backend tasks |
| [open-design](https://open-design.ai/) | CURATED_OPTIONAL | MIT | Explore visual mockups and interactive prototypes locally before locking tokens | CLI-only backend tasks |
| [refero-design](https://github.com/referodesign/refero_skill) | CURATED_OPTIONAL | site-terms | SaaS dashboard or product UX research | MCP is AUTH_REQUIRED / PRO and the job can use public Refero pages instead |
| [refero-mcp](https://api.refero.design/mcp) | CURATED_OPTIONAL | site-terms | human has Refero Pro and named Refero MCP | no Pro token — use refero-public instead |
| [shadcn-ui](https://ui.shadcn.com/) | CURATED_OPTIONAL | MIT | college web primitives | an operator HUD |
| [charles-skills](https://github.com/LemonFace0309/charles-skills) | REFERENCE | MIT | Inspect curated workflow and frontend prompt patterns | replacing Orchestra ow-* workflow skills |
| [horizonx-reference](https://horizonx.ai/) | REFERENCE | proprietary | human named HorizonX as a research reference | install as core |
| [juliobsz-skills](https://github.com/juliobsz/skills) | REFERENCE | MIT | Benchmark single-prompt editorial website patterns against Orchestra multi-gate pipeline | replacing Orchestra Design Lab and golden stills |
| [kexsio-animations](https://www.kexsio.com/) | REFERENCE | proprietary | named animation craft reference | make it a runtime dependency |
| [lapa](https://www.lapa.ninja/) | REFERENCE | site-terms | landing-page visual research | backend-only |
| [mengto-skills](https://github.com/MengTo/Skills) | REFERENCE | MIT | Track upstream refinements to build-awwwards-quality-sites and ThreeUI craft patterns | installing redundant skills over Orchestra curated skills |
| [motionsites-ai](https://motionsites.ai/) | REFERENCE | proprietary | named motion reference for visual research | use as the app motion engine |
| [refero-public](https://refero.design/) | REFERENCE | site-terms | SaaS or product UI research without Pro | backend-only |
| [saasframe](https://www.saasframe.io/) | REFERENCE | site-terms | SaaS product UI research | the surface is not a SaaS product |
| [trickle-library](https://www.trickle.so/) | REFERENCE | proprietary | human named Trickle as a research reference | install as core |
| [arc-ui](https://uiarc.dev/) | BOOKMARK | site-terms | Source clean React UI patterns without adding extra runtime kits | duplicating shadcn primitives already in the repo |
| [code-painter](https://github.com/JasBlack/code-painter) | BOOKMARK | see-upstream | Reference progressive stroke painting algorithms for creative hero visuals | standard UI layout or SaaS components |
| [componentry](https://componentry.dev/) | BOOKMARK | site-terms | Review polished SaaS and product component ergonomics | installing full paid suites |
| [designmd-app](https://designmd.app/) | BOOKMARK | site-terms | Inspect or draft structured DESIGN.md design token specs quickly | bypassing human design approval |
| [designmd-co](https://www.designmd.co/) | BOOKMARK | site-terms | Compare token conventions across editorial and SaaS DESIGN.md examples | copying an unrelated site palette verbatim |
| [details-so](https://www.details.so/inspo) | BOOKMARK | site-terms | Examine crisp borders, hairlines, footers, and hover details from shipped sites | copying proprietary brand identity |
| [dribbble](https://dribbble.com/) | BOOKMARK | site-terms | Gather art direction and illustration mood references | treating non-functional Dribbble shots as UI architecture |
| [gradientdeck-ui](http://ui.gradientdeck.com) | BOOKMARK | site-terms | Reference restrained multi-stop lighting surfaces when dark mode calls for depth | editorial paper themes or anti-slop minimalism |
| [jiro-build](https://jiro.build/) | BOOKMARK | site-terms | Study editorial layout grids and disciplined monochrome/accent palettes | Playful/3D arcade styles |
| [k95-studio](https://k95.it/en) | BOOKMARK | site-terms | high-density editorial layout | the chosen route does not name this resource |
| [motion-site-prompts](https://app.notion.com/p/3b9b7dda6ca48026acd1c43af8a5e96a) | BOOKMARK | site-terms | Spark bespoke motion concepts during Design Lab ideation | stacking multiple motion engines |
| [not-your-type](https://www.notyourtype.nl/) | BOOKMARK | site-terms | licensed font / logo study when named | scraping font files directly |
| [noth-in](https://www.noth.in/) | BOOKMARK | site-terms | radical typographic restraint | the chosen route does not name this resource |
| [onepagelove](https://onepagelove.com/) | BOOKMARK | site-terms | Benchmark single-page narrative structure and section transitions | multi-route enterprise apps |
| [oversight-supply](https://supply.madebyoversight.com/) | BOOKMARK | site-terms | Compare editorial section proportions and whitespace balance | importing Webflow runtime wrappers |
| [peter-oravec](https://peteroravec.com/) | BOOKMARK | site-terms | minimalist portfolio design | the chosen route does not name this resource |
| [planes-ui](https://useplanes.com/) | BOOKMARK | site-terms | Find polished animated shadcn primitives before custom-coding UI controls | stacking multiple animation libraries on one surface |
| [playgrnd-tools](https://www.playgrnd.tools/) | BOOKMARK | site-terms | Craft organic paper grain, dithering, or geometric SVG accents when assets are scarce | ordinary CRUD SaaS |
| [reelfolio](https://reelfolio.io/) | BOOKMARK | site-terms | Study interactive case-study reels and video-led hero pacing | text-only docs sites |
| [skecher-ui](https://skecher-ui.com/) | BOOKMARK | site-terms | Explore subtle React motion states for cards, toggles, and controls | backend jobs or reduced-motion violations |
| [sketch-design-tools](https://tools.sketchdesign.club/) | BOOKMARK | site-terms | Generate quick procedural visual textures or typographic treatments | backend or data pipelines |
| [space-ui](https://www.spaceui.one/) | BOOKMARK | site-terms | Inspect curated React landing and app components for adaptation | copying an entire generic template |
| [thepromptmania](https://thepromptmania.com/categories/coding/) | BOOKMARK | site-terms | Consult reusable coding prompt structures | replacing Orchestra structured worker capsules |
| [wall-of-portfolios](https://www.wallofportfolios.in/) | BOOKMARK | site-terms | Study real portfolio information architecture, pacing, and case-study framing | SaaS dashboards or copying layout directly |

## 3D, WebGL, Shaders, Motion & Icons (40)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [build-awwwards-quality-sites](https://github.com/MengTo/Skills) | ACTIVE | MIT | an award-style marketing site | a dashboard or a one-control change |
| [drei](https://github.com/pmndrs/drei) | ACTIVE | MIT | R3F helpers (Stage, Environment, Html, useGLTF) | pure 2D layouts |
| [emil-design-eng](https://emilkowal.ski/) | ACTIVE | MIT | micro-interaction implementation | backend tasks |
| [gsap](https://gsap.com/) | ACTIVE | Standard GreenSock License | complex timeline animation | simple css hover |
| [gsap-core](https://gsap.com) | ACTIVE | MIT | Design Lab motion engine is GSAP | the approved card named CSS, Motion, or React Bits as the one engine |
| [hugeicons](https://hugeicons.com) | ACTIVE | Commercial / Free Tier | consistent stroke icon system | feather or lucide already chosen and sufficient |
| [its-hover](https://hover.dev) | ACTIVE | site-terms | rich button hovers | mobile-only screens without pointer |
| [lenis](https://lenis.darkroom.engineering/) | ACTIVE | MIT | premium scroll experience | basic content sites |
| [r3f](https://docs.pmnd.rs/react-three-fiber) | ACTIVE | MIT | 3D spatial UI | pure 2D flat layouts |
| [react-bits](https://reactbits.dev/) | ACTIVE | MIT | college web | stacking with full GSAP suite unnecessarily |
| [react-spring](https://www.react-spring.dev/) | ACTIVE | MIT | physics-based spring animations | already using GSAP or Motion.dev in same project |
| [shaders-com](https://shaders.com/) | ACTIVE | site-terms | WebGL custom shaders | flat 2D interfaces |
| [three-js](https://github.com/mrdoob/three.js) | ACTIVE | MIT | 3D website, WebGL, interactive 3D, spatial experience, shader, canvas, 3D interaction | pure 2D layout |
| [transitions-dev](https://transitions.dev) | ACTIVE | site-terms | page transition choreographies | single page static forms |
| [uiverse](https://uiverse.io) | ACTIVE | MIT | custom css buttons | full application architecture |
| [animate-icons](https://animateicons.com) | CURATED_OPTIONAL | site-terms | hover micro-interactions on icons | distracting looping animations |
| [animemaster](https://github.com/juliangarnier/anime) | CURATED_OPTIONAL | MIT | discrete svg animation | gsap already handles choreographies |
| [liquid-glass](https://github.com/dashersw/liquid-glass-js) | CURATED_OPTIONAL | MIT | liquid refractive glass effects | low-end mobile devices |
| [liquid-logo](https://github.com/akella/liquid-logo) | CURATED_OPTIONAL | MIT | interactive brand mark | static logo headers |
| [magic-ui-oss](https://github.com/magicuidesign/magicui) | CURATED_OPTIONAL | MIT | named Magic UI OSS component | another motion kit already chosen |
| [morphicons](https://github.com/alexkuz/morphicons) | CURATED_OPTIONAL | MIT | hamburger to close morph | static icon states |
| [motion-primitives](https://motion-primitives.com) | CURATED_OPTIONAL | see-upstream | named Motion Primitives on the card | the one motion engine is already GSAP or React Bits |
| [moving-icons](https://movingicons.dev) | CURATED_OPTIONAL | MIT | interactive status icons | static document icons |
| [r3f-scroll-rig](https://github.com/14islands/r3f-scroll-rig) | CURATED_OPTIONAL | MIT | scroll-driven 3D named on the card | no scroll-linked scene |
| [react-postprocessing](https://github.com/pmndrs/react-postprocessing) | CURATED_OPTIONAL | MIT | cinematic 3D look named on the card | simple R3F scene without cinematic grade |
| [scroll-world](https://github.com/oso95/scroll-world) | CURATED_OPTIONAL | MIT | 3D scroll storytelling journey | standard corporate landing pages |
| [shadergradient](https://github.com/ruucm/shadergradient.git) | CURATED_OPTIONAL | MIT | liquid background | minimalist monochrome surfaces |
| [vgpu-shaders](https://github.com/vercel-labs/vgpu) | CURATED_OPTIONAL | MIT | webgpu compute passes | standard html5 canvas |
| [cloudai-x-threejs-skills](https://github.com/CloudAI-X/threejs-skills) | REFERENCE | MIT | Reference Three.js shader, lighting, geometry, and animation patterns without stacking runtimes | ordinary 2D layouts or loading a second 3D skill pack alongside creative-3d-web |
| [threeui](https://github.com/MengTo/threeui) | REFERENCE | MIT | 3D spatial buttons | operator HUD surfaces |
| [animmasterlib](https://animmasterlib.dev/) | BOOKMARK | site-terms | Inspect curated animation choreography examples across UI triggers | stacking multiple runtime animation engines |
| [collidingscopes-liquid-logo](https://github.com/collidingScopes/liquid-logo) | BOOKMARK | MIT | Render interactive fluid metallic distortions on vector marks in WebGL | ordinary dashboards or unapproved decorative WebGL |
| [cursor-lab-ui](https://cursor-lab-ui.vercel.app/) | BOOKMARK | site-terms | Benchmark cursor tracking inertia and hover affordances cleanly | touch/mobile viewports or utility SaaS forms |
| [keyline-icons](https://keyline.design) | BOOKMARK | site-terms | bespoke icon design | standard ready-made icon libraries |
| [koi-login-study](https://madebysourasith-sudo.github.io/koi-login/) | BOOKMARK | site-terms | Study stateful reactive visuals tied directly to user input focus/privacy | copying assets or adding distracting motion to B2B logins |
| [lathe-blueprint-study](https://experiments.thisiswhitespace.com/lathe-blueprint) | BOOKMARK | site-terms | Study drafting-table blueprint aesthetics and clean wireframe projection in WebGL | unrelated business apps |
| [lax-space](https://www.laxspace.co/) | BOOKMARK | site-terms | 3D orbit camera controls | the chosen route does not name this resource |
| [wairk-studio](https://wairk.fr/) | BOOKMARK | site-terms | sharp angled layouts | the chosen route does not name this resource |
| [motion-dev](https://motion.dev/) | PROJECT_ONLY | MIT | React component animations | conflicting with GSAP in same project |
| [playcanvas](https://github.com/playcanvas/engine) | EXPERIMENTAL | MIT | human named PlayCanvas and showed why CSS DOM Canvas2D and R3F cannot produce the scene | no justification vs CSS DOM Canvas2D R3F |

## Security, Audits & Secret Hygiene (17)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [ow-skill-security-check](https://github.com/aliksir/claude-code-ow-skill-security-check) | ACTIVE | see-upstream | before vendoring a new third-party skill | ordinary coding turn with no new skill |
| [rea](https://github.com/morluto/rea) | ACTIVE | MIT | Inspect and explain shipped binaries, APKs, or bundles the operator owns or is authorized to analyze | Java is missing, target ownership is unverified, or target is source-code architecture analysis |
| [semgrep](https://semgrep.dev/) | ACTIVE | LGPL-2.1 | automated code security linting | the chosen route does not name this resource |
| [strix](https://strix.ai/) | ACTIVE | MIT | pre-release security scan | scanning third-party networks without authorization |
| [astrix-mcp-wrapper](https://github.com/astrix-security/mcp-secret-wrapper) | CURATED_OPTIONAL | MIT | Eliminate plaintext API secrets in shared MCP config files and dotfiles | MCP servers requiring zero credentials |
| [cloudflare-security-audit](https://github.com/cloudflare/security-audit-skill) | CURATED_OPTIONAL | MIT | Run structured diff-level or whole-repo coverage-tracked security audits on owned code | unowned third-party systems or global skills/ sync without stripping symlinks |
| [codebase-memory-mcp](https://github.com/DeusData/codebase-memory-mcp) | CURATED_OPTIONAL | MIT | large application repository | auto-install on every host |
| [composio](https://github.com/ComposioHQ/composio) | CURATED_OPTIONAL | Apache-2.0 | Wire managed OAuth integrations inside user-built SaaS apps cleanly | ordinary dev workflow where host MCPs already connect tools |
| [firecrawl](https://github.com/firecrawl/firecrawl) | CURATED_OPTIONAL | AGPL-3.0 | On-demand public URL to markdown | LinkedIn Instagram LeetCode scrapers |
| [magic-ui-mcp](https://magicui.design/docs/mcp) | CURATED_OPTIONAL | MIT | named Magic UI component install via MCP | MCP not Connected — use magic-ui-oss URLs |
| [serena](https://github.com/oraios/serena) | CURATED_OPTIONAL | MIT | Optional symbol-level repo intelligence on a named large codebase | always-on MCP |
| [tailkit-mcp](https://tailkit.com) | CURATED_OPTIONAL | site-terms | human has a paid Tailkit license and named the MCP | no paid Tailkit license — use the tailkit public reference row |
| [twenty-first-dev](https://21st.dev) | CURATED_OPTIONAL | site-terms | human named 21st.dev | MCP not Connected — use public catalog URLs instead |
| [pentagi](https://github.com/vxcontrol/pentagi) | BOOKMARK | MIT | Compare autonomous security testing playbooks | third-party targets or replacing Strix |
| [desktop-commander-mcp](https://github.com/wonderwhy-er/DesktopCommanderMCP) | PRIVILEGED | unknown | human explicitly named Desktop Commander or desktop-automation for this session | not explicitly named |
| [getlayers](https://getlayers.ai) | PURCHASE_PENDING | site-terms | One generative section or 3D/shader scene, then tint | Purchase is pending — do not connect https://mcp.getlayers.ai/mcp |
| [mcp-servers-catalog](https://github.com/modelcontextprotocol/servers) | CATALOG | MIT | look up an official MCP server by name | bulk install |

## Backend, TypeScript, Code Health & Architecture (19)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [hallmark](https://github.com/Nutlope/hallmark) | ACTIVE | see-upstream | after Playwright stills exist | gate is still PENDING |
| [mermaid](https://github.com/mermaid-js/mermaid) | ACTIVE | MIT | architecture diagram in README or docs | no structure in the repo to ground |
| [playwright](https://playwright.dev/) | ACTIVE | Apache-2.0 | Verify our running app in a real browser | pure backend endpoints |
| [supabase](https://supabase.com) | ACTIVE | Apache-2.0 | idea.md or repo names Supabase | frontend-only with no cloud data |
| [archify](https://github.com/tt-a1i/archify) | CURATED_OPTIONAL | MIT | a diagram job wants a second look at structure after ow-diagrams | replacing Mermaid |
| [coderabbit-skills](https://github.com/coderabbitai/skills) | CURATED_OPTIONAL | MIT | Automate structured diff review and triage PR findings without blind patches | replacing Orchestra correctness + simplify clean-context judge reviews |
| [diagram-design](https://github.com/cathrynlavery/diagram-design) | CURATED_OPTIONAL | MIT | Create crisp bespoke SVG architectural, data-flow, or timeline diagrams beyond Mermaid boxes | standard README Mermaid flowcharts covered by ow-diagrams |
| [fallow](https://github.com/fallow-rs/fallow) | CURATED_OPTIONAL | MIT | Measure TS/JS dead code, circular dependencies, and duplication deterministically before refactoring | Go/Python-only repos or purely visual UI tasks |
| [google-artemis](https://github.com/google/artemis) | CURATED_OPTIONAL | Apache-2.0 | Automate natural-language QA flows on Android devices and emulators with log evidence | web-only tasks or standard single-screen Compose previews |
| [paperbanana](https://github.com/dwzhu-pku/PaperBanana) | CURATED_OPTIONAL | MIT | Generate structured scientific methodology illustrations grounded in real paper metrics | never fabricate metrics, ablations, or experimental plots |
| [phone-harness](https://github.com/phone-harness/phone-harness) | CURATED_OPTIONAL | see-upstream | Drive mobile UI interactions programmatically during end-to-end QA | web apps or Expo unit tests |
| [playwright-cli](https://github.com/microsoft/playwright-cli) | CURATED_OPTIONAL | Apache-2.0 | Optional headed CLI beside Playwright MCP | playwright-cli install --skills -g |
| [chromatic](https://www.chromatic.com/) | REFERENCE | unspecified | a product repo already pays for Chromatic | claiming Chromatic is connected |
| [conductor-oss](https://github.com/conductor-oss/conductor) | REFERENCE | Apache-2.0 | Reference production DAG scheduling, retry policies, and task state transitions | deploying JVM microservices or a second conductor daemon alongside Orchestra |
| [context-engineering-skills](https://github.com/muratcankoylan/Agent-Skills-for-Context-Engineering) | REFERENCE | MIT | Guide context budgeting, session compaction, and worker capsule isolation in Orchestra | installing bulk prompt markdown into every workspace |
| [google-harness2](https://github.com/google-research/harness2) | REFERENCE | Apache-2.0 | Structure deterministic multi-trial benchmark harnesses | routine app coding |
| [skillopt](https://github.com/microsoft/SkillOpt) | REFERENCE | MIT | Measure whether a skill rewrite improves task pass rate without exceeding context budget | auto-editing promoted skills without paired trials |
| [effortless](https://github.com/HeyCubit/effortless) | BOOKMARK | MIT | Adjust model reasoning budget per prompt complexity cleanly | modifying managed IDE binaries |
| [paseo](https://github.com/getpaseo/paseo) | BOOKMARK | MIT | Inspect mobile/remote session notification patterns across local agents | running a second orchestrator alongside Orchestra |

## Mobile, Android & iOS Tooling (6)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [android-vibration-effect](https://developer.android.com/reference/android/os/VibrationEffect) | ACTIVE | vendor-documentation | Android haptic effects | desktop-only web apps |
| [apple-playing-haptics](https://developer.apple.com/design/human-interface-guidelines/playing-haptics) | ACTIVE | vendor-documentation | iOS sensory feedback implementation | desktop-only web apps |
| [skillui](https://github.com/amaancoderx/npxskillui) | ACTIVE | MIT | user supplies reference URL | wholesale cloning |
| [apklab](https://github.com/APKLab/APKLab) | CURATED_OPTIONAL | MIT | Inspect Android APK manifests, resources, and smali/Java structures for owned security reviews | proprietary third-party APKs without authorization |
| [xtool](https://github.com/xtool-org/xtool) | CURATED_OPTIONAL | MIT | Build/package SwiftPM iOS targets from Windows/Linux machines | Expo Managed builds handled via EAS CLI or Android-only apps |
| [appllama-skills](https://github.com/Appllama/appllama-skills) | BOOKMARK | see-upstream | Browse proven native mobile layout and onboarding heuristics | overriding expo-native-ui conventions |

## Docs, Research Papers, ML, Search, Voice & Video (26)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [agent-reach](https://github.com/Panniantong/Agent-Reach) | ACTIVE | MIT | Read public discussions across X, Reddit, YouTube, and GitHub without paid search APIs | posting, commenting, DMs, login walls, or private profiles |
| [ow-diagrams](https://github.com/jovd83/ow-diagrams) | ACTIVE | see-upstream | README architecture | pixel UI work |
| [pretty-mermaid](https://github.com/imxv/Pretty-mermaid-skills) | ACTIVE | see-upstream | render Mermaid to SVG after ow-diagrams | no diagram to render |
| [scrapling](https://github.com/D4Vinci/Scrapling.git) | ACTIVE | BSD-3-Clause | Primary public-page DOM extract for research | bulk unauthorized scraping |
| [akshar-hindi-hinglish](https://github.com/AnshSinglaDev/Akshar-hindi-hinglish) | CURATED_OPTIONAL | MIT | Handle Romanized Hinglish to Devanagari text processing inside Python NLP apps | English-only software projects |
| [alphaxiv-openresearch](https://github.com/alphaXiv/OpenResearch) | CURATED_OPTIONAL | Apache-2.0 | Discover and cite real preprints with verifiable titles, authors, and arXiv identifiers | inventing DOIs or citing unverified summaries |
| [crawl4ai](https://github.com/unclecode/crawl4ai) | CURATED_OPTIONAL | Apache-2.0 | Fallback public crawler if Scrapling and Firecrawl cannot run | global pip install |
| [expo-speech](https://docs.expo.dev/versions/latest/sdk/speech/) | CURATED_OPTIONAL | MIT | text-to-speech accessibility | silent HUD interfaces |
| [ppt-master](https://github.com/hugohe3/ppt-master) | CURATED_OPTIONAL | MIT | Generate rich native PowerPoint decks with real OOXML charts and custom .pptx template support | simple Markdown decks or when host pptx already satisfies the brief |
| [presenton](https://github.com/presenton/presenton) | CURATED_OPTIONAL | see-upstream | generate a slide deck | methods paper |
| [soup-llm](https://github.com/MakazhanAlpamys/Soup) | CURATED_OPTIONAL | see-upstream | fine-tune an LLM | 31st global skill |
| [google-research-repo](https://github.com/google-research/google-research) | REFERENCE | Apache-2.0 | Look up verified research baseline implementations per paper subfolder | cloning the entire multi-gigabyte monorepo |
| [understand-anything](https://github.com/Egonex-AI/Understand-Anything) | REFERENCE | unspecified | a repo audit wants an optional second explanation of a codebase | replacing ponytail-audit |
| [ai-job-search](https://github.com/MadsLorentzen/ai-job-search) | BOOKMARK | see-upstream | Evaluate job descriptions and tailor resumes from user notes without scraping portals | automated job-board scraping or auto-applying |
| [alephdata](https://github.com/alephdata/aleph) | BOOKMARK | MIT | Entity indexing across public corporate registries and document dumps | unauthorized scraping |
| [avgn](https://github.com/timsainb/avgn) | BOOKMARK | MIT | Cluster and project sequential audio/spectrogram units in ML experiments | app UI TTS or SFX generation |
| [digup](https://github.com/ARahim3/DigUp) | BOOKMARK | see-upstream | Search local archives, screenshots, and PDFs semantically offline | repo code search handled cleanly by ripgrep |
| [lemo-opuscar](https://github.com/lemomo-ai/lemo-opuscar) | BOOKMARK | see-upstream | Explore visual style grammars for code-rendered short launch films | copying unlicensed files into MIT repos |
| [mirofish](https://github.com/666ghj/MiroFish) | BOOKMARK | MIT | Explore agent-based simulation experiments | orchestrating software builds |
| [onetake](https://github.com/feitangyuan/onetake) | BOOKMARK | see-upstream | Design seamless continuous transitions between feature demos in launch videos | copying unlicensed upstream code |
| [onyx-search](https://github.com/onyx-dot-app/onyx) | BOOKMARK | MIT | Reference self-hosted connector RAG UI and permissions architecture | ordinary coding or Obsidian vault tasks |
| [rag-anything](https://github.com/hkuds/RAG-Anything) | BOOKMARK | MIT | Index text, images, tables, and equations together inside an application RAG backend | agent personal memory (Obsidian vault stays Brain) |
| [unlimited-ocr](https://github.com/baidu/Unlimited-OCR) | BOOKMARK | Apache-2.0 | Parse long multi-page scanned PDFs and dense technical tables accurately | born-digital Markdown or selectable-text PDFs |
| [voicestudio](https://github.com/debpalash/voicestudio) | BOOKMARK | AGPL-3.0 | Run local multilingual speech synthesis, dubbing, or voice prototyping offline without paid API quotas | proprietary SaaS distribution unless AGPL-3.0 terms are accepted or another MIT TTS model is chosen |
| [vox-director](https://github.com/Alisa0808/vox-director) | BOOKMARK | see-upstream | Structure multi-shot demo video pacing and timing beats | web UI motion |
| [vox-motion-graphics](https://github.com/Anil-matcha/vox-ai-motion-graphics-generator) | BOOKMARK | see-upstream | Inspect prompt-to-motion-graphics pipeline patterns for launch reels | replacing HyperFrames in ow-video |

## Additional Utilities & References (98)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [anatomy](https://github.com/wheresryan22/anatomy) | ACTIVE | MIT | an isometric explainer figure | a box-and-arrow diagram |
| [anti-slop-ajonai](https://github.com/ItsRealAJ/Anti-Slop-Frontend-Skill) | ACTIVE | MIT | design system synthesis | 31st global skill |
| [apple-hig-typography](https://developer.apple.com/design/human-interface-guidelines/typography) | ACTIVE | vendor-documentation | iOS typography audit | the chosen route does not name this resource |
| [codrops](https://tympanus.net/codrops/) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [constraint-driven-development](https://github.com/addyosmani/agent-skills/blob/301b02b12bff98e4688e6984af6556802322bbde/skills/constraint-driven-development/SKILL.md) | ACTIVE | MIT | a quality bar is needed before a build | installing the rest of the Addy Osmani pack |
| [curationist](https://curationist.org) | ACTIVE | site-terms | heritage brand aesthetics | generic stock photography |
| [design-md](https://designmd.io) | ACTIVE | site-terms | design system documentation | simple bug fix |
| [domain-modeling](https://github.com/mattpocock/skills/blob/4ae2317ddb22b046e26455e4f9c9b3aaaf62212d/skills/engineering/domain-modeling/SKILL.md) | ACTIVE | MIT | a new product needs a glossary or an ADR | reading an existing glossary without changing the model |
| [egm-draft](https://github.com/google/elephant-goldfish-model) | ACTIVE | Apache-2.0 | write a design doc | the task already names the file to fix |
| [egm-resolve](https://github.com/google/elephant-goldfish-model) | ACTIVE | Apache-2.0 | resolve a spec review | there is no review to resolve |
| [egm-review](https://github.com/google/elephant-goldfish-model) | ACTIVE | Apache-2.0 | review a spec before build | a STANDARD fix that names the file |
| [egm-review-loop](https://github.com/google/elephant-goldfish-model) | ACTIVE | Apache-2.0 | repeat a spec review until the findings settle | a single review pass is enough |
| [expo-haptics](https://docs.expo.dev/versions/latest/sdk/haptics/) | ACTIVE | MIT | React Native tactile feedback | pure web without touch screen |
| [floorplan](https://github.com/haydenschmitty/floorplan) | ACTIVE | MIT | a map of a codebase the operator has | a one-off architecture chart with no repository |
| [fontshare](https://www.fontshare.com) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [fontsource](https://fontsource.org) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [godly](https://godly.website) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [grilling](https://github.com/mattpocock/skills/blob/4ae2317ddb22b046e26455e4f9c9b3aaaf62212d/skills/productivity/grilling/SKILL.md) | ACTIVE | MIT | intent or acceptance is unclear on a new product | the brief already names intent and acceptance |
| [impeccable](https://github.com/pbakaus/impeccable) | ACTIVE | MIT | frontend visual audit | backend tasks |
| [lapa-ninja](https://www.lapa.ninja) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [lighthouse](https://github.com/GoogleChrome/lighthouse) | ACTIVE | Apache-2.0 | production build audit | development hot-reload iteration |
| [lucide](https://lucide.dev) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [material-3-typography](https://m3.material.io/styles/typography/overview) | ACTIVE | vendor-documentation | Android typography scale | the chosen route does not name this resource |
| [mcp-builder](https://github.com/anthropics/skills) | ACTIVE | Apache-2.0 | build an MCP server | a job that only calls an existing MCP |
| [mdn-css-fonts](https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_fonts) | ACTIVE | vendor-documentation | web font implementation | the chosen route does not name this resource |
| [mobbin](https://mobbin.com) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [no-ai-slop](https://github.com/petergyang/no-ai-slop) | ACTIVE | MIT | design system synthesis | the chosen route does not name this resource |
| [nypl-digital-collections](https://digitalcollections.nypl.org) | ACTIVE | site-terms | historical maps | minimalist saas apps |
| [openhuman](https://tinyhumans.ai/openhuman) | ACTIVE | Apache-2.0 | native desktop workflow automation | cloning monorepo into project |
| [openhuman-portal](https://tinyhumans.ai/openhuman) | ACTIVE | site-terms | OpenHuman desktop client setup | the chosen route does not name this resource |
| [ow-docs](https://github.com/mahik504/orchestra-workflow) | ACTIVE | MIT | methods paper | invented sources |
| [ow-ship-safe](https://github.com/orchestra-org/ow-ship-safe) | ACTIVE | MIT | adding auth endpoints | attacking external systems |
| [pexels](https://www.pexels.com) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [phosphor-icons](https://phosphoricons.com) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [ponytail](https://github.com/DietrichGebert/ponytail) | ACTIVE | MIT | session context distillation | installing third-party OpenCode plugin directly |
| [postgres-best-practices](https://github.com/neondatabase/postgres-skills) | ACTIVE | see-upstream | schema design | Expo-without-db jobs |
| [react-best-practices](https://github.com/vercel-labs/agent-skills/tree/main/skills/react-best-practices) | ACTIVE | Apache-2.0 | React or Next.js implementation or review | PySimpleGUI, papers, or non-React jobs |
| [reactbits-portal](https://reactbits.dev/) | ACTIVE | site-terms | college web | the chosen route does not name this resource |
| [receiving-code-review](https://github.com/obra/superpowers) | ACTIVE | MIT | review feedback arrives before the next edit | enabling the Superpowers plugin |
| [refero-design-gallery](https://refero.design) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [rijksmuseum-archive](https://www.rijksmuseum.nl/en/research/conduct-research/data) | ACTIVE | site-terms | high-res art scans | contemporary flat vector ui |
| [rive](https://rive.app) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [stitch-mcp](https://stitch.googleapis.com/mcp) | ACTIVE | vendor-service | Stitch design sync | backend without UI |
| [stitch-studio](https://stitch.withgoogle.com) | ACTIVE | site-terms | 2D screen design lock | the chosen route does not name this resource |
| [thesvg](https://thesvg.xyz) | ACTIVE | site-terms | high quality brand vector logos | raster photos |
| [threejs](https://threejs.org) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [to-tickets](https://github.com/mattpocock/skills/blob/4ae2317ddb22b046e26455e4f9c9b3aaaf62212d/skills/engineering/to-tickets/SKILL.md) | ACTIVE | MIT | a plan needs to become work items | the task is one ticket already |
| [unlazy](https://github.com/Leonxlnx/unlazy) | ACTIVE | see-upstream | claiming DONE FIXED VERIFIED PASSED SHIPPED | the job is a planning packet with no completion claim |
| [unslop](https://github.com/heydamir/unslop) | ACTIVE | CC-BY-4.0 | unslop a screen that already exists | the screen does not exist yet |
| [unsplash](https://unsplash.com) | ACTIVE | unspecified | a visual task needs a public reference | copying the asset, the copy, or the logo |
| [ux-planet](https://uxplanet.org) | ACTIVE | site-terms | ux usability audit | low-level backend bug |
| [webapp-testing](https://github.com/anthropics/skills) | ACTIVE | Apache-2.0 | a running web app needs a journey check | a change with no running page |
| [aceternity-ui](https://ui.aceternity.com/) | CURATED_OPTIONAL | site-terms | one named Aceternity echo on the card | operator HUD |
| [agent-browser](https://github.com/vercel-labs/agent-browser) | CURATED_OPTIONAL | see-upstream | foreign-site browser ops the human named | the target is our own running app — use Playwright |
| [blader-humanizer](https://github.com/blader/humanizer) | CURATED_OPTIONAL | MIT | humanize this | 31st global skill |
| [cult-ui](https://www.cult-ui.com) | CURATED_OPTIONAL | see-upstream | one named Cult echo on the stack card | operator HUD |
| [ditther](https://www.ditther.com/) | CURATED_OPTIONAL | site-terms | retro-digital dither textures | sleek corporate SaaS |
| [elevenlabs](https://elevenlabs.io/) | CURATED_OPTIONAL | Proprietary | expressive AI narrator voice | pure code refactoring tasks |
| [graphify](https://github.com/Graphify-Labs/graphify) | CURATED_OPTIONAL | see-upstream | map a large foreign codebase | replace the private markdown Brain |
| [hyperui](https://hyperui.dev) | CURATED_OPTIONAL | MIT | named HyperUI block as a starting pattern | PREMIUM 3D jobs that need R3F not Tailwind blocks |
| [jcode](https://github.com/1jehuang/jcode) | CURATED_OPTIONAL | see-upstream | Fifth executor against an OpenAI-compatible endpoint | Cursor, Antigravity, or Claude Code is already conducting |
| [kokonut-ui](https://kokonutui.com) | CURATED_OPTIONAL | see-upstream | Design Lab named Kokonut | another kit already approved on the card |
| [mapcn](https://github.com/AnmolSaini16/mapcn) | CURATED_OPTIONAL | MIT | interactive mapping components | standard non-geographic dashboards |
| [neobrutalism](https://neobrutalism.com/) | CURATED_OPTIONAL | site-terms | college projects | operator HUD |
| [pryzm-design](https://pryzm.design/) | CURATED_OPTIONAL | site-terms | mesh gradient generation | operator HUD core |
| [screenshot-to-code](https://github.com/abi/screenshot-to-code) | CURATED_OPTIONAL | MIT | human attached a screenshot or mock and asked to recreate layout | cloning logos trademarks or their source |
| [smooth-ui](https://smoothui.dev/) | CURATED_OPTIONAL | site-terms | college web single block echo | operator HUD |
| [unlumen-ui](https://ui.unlumen.com/) | CURATED_OPTIONAL | site-terms | college web dark mode block echo | operator HUD |
| [vanta](https://www.vantajs.com/) | CURATED_OPTIONAL | MIT | college project hero backgrounds | operator HUD |
| [awesome-chatgpt-prompts](https://github.com/f/awesome-chatgpt-prompts) | REFERENCE | CC0-1.0 | need a targeted public prompt from the UI, frontend, architecture, coding, agents, or design categories | the job already has an Orchestra protocol for this step |
| [awesome-prompts](https://github.com/ai-boost/awesome-prompts) | REFERENCE | see-upstream | second public prompt catalog when awesome-chatgpt-prompts has no fit | already used one targeted prompt this turn |
| [data-engineer-handbook](https://github.com/DataExpert-io/data-engineer-handbook) | REFERENCE | unspecified | a data-engineering question needs a public handbook | installing it as a skill |
| [devops-skills](https://github.com/arjunprabhulal/devops-skills) | REFERENCE | see-upstream | human named a specific DevOps theme (CI/CD, Docker, deploy, observability, reliability) and existing Orchestra skills do not cover it | ordinary coding turn |
| [egm-bootstrap](https://github.com/google/elephant-goldfish-model) | REFERENCE | Apache-2.0 | a record that this EGM skill was evaluated | use floorplan for a codebase map |
| [egm-brainstorm](https://github.com/google/elephant-goldfish-model) | REFERENCE | Apache-2.0 | a record that this EGM skill was evaluated | use grilling or ow-brainstorm |
| [egm-drift-report](https://github.com/google/elephant-goldfish-model) | REFERENCE | Apache-2.0 | a record that this EGM skill was evaluated | use floorplan to refresh a map |
| [frontend-design-claude-optional](https://github.com/anthropics/skills) | REFERENCE | see-upstream | Claude host already has frontend-design installed locally | any job that would copy the proprietary tree into orchestra-workflow |
| [hermes-agent](https://github.com/nousresearch/hermes-agent) | REFERENCE | Apache-2.0 | local model function-calling architecture research | replacing orchestra conductor |
| [markitdown](https://github.com/microsoft/markitdown) | REFERENCE | unspecified | a document the operator already has needs a markdown conversion | copying the tool into this method repo |
| [overleaf](https://www.overleaf.com/) | REFERENCE | proprietary | ow-research-paper or methods writeup needs LaTeX collaboration | visual product work |
| [planning-with-files](https://github.com/OthmanAdi/planning-with-files) | REFERENCE | MIT | Prevent long-context drift across sessions using persistent Markdown planning files on disk | installing a parallel planner over ow-forge and ow-wave |
| [prompt-master](https://github.com/nidhinjs/prompt-master) | REFERENCE | MIT | Structure vague creative or technical prompts into crisp deliverables and constraints | rewriting a user brief secretly without human review |
| [skiper-ui](https://skiper-ui.com/) | REFERENCE | MIT | college kit assembly | operator HUD |
| [storybook](https://github.com/storybookjs/storybook) | REFERENCE | unspecified | a product repo already uses Storybook for one component | adding Storybook to this method repo |
| [tailkit](https://tailkit.com) | REFERENCE | site-terms | human named Tailkit | another free kit already covers the control |
| [taste-skill](https://github.com/Leonxlnx/taste-skill) | REFERENCE | MIT | a record that taste-skill was evaluated | taste-design already writes DESIGN.md |
| [trailofbits-skills](https://github.com/trailofbits/skills) | REFERENCE | CC-BY-SA-4.0 | a record that the Trail of Bits skill pack was evaluated | ow-ship-safe and ow-semgrep stay the security route |
| [vercel-agent-skills](https://github.com/vercel-labs/agent-skills) | REFERENCE | Apache-2.0 | web interface guidelines check | npx skills add --all |
| [watermelon-ui](https://ui.watermelon.sh/) | REFERENCE | MIT | one control needs a production-style block after existing components, shadcn, and React Bits | loading every kit |
| [build-your-own-x](https://github.com/codecrafters-io/build-your-own-x) | BOOKMARK | CC0-1.0 | systems building reference | cloning entire monorepo |
| [google-opal](https://opal.google/) | BOOKMARK | site-terms | the chosen route or the human named google-opal | always-on in the classify loop |
| [gsd-core](https://github.com/open-gsd/gsd-core) | BOOKMARK | unknown | human asked to compare Orchestra with GSD Core patterns | do not install; Orchestra remains the control plane |
| [pretext](https://github.com/chenglou/pretext) | BOOKMARK | MIT | dense HUD text layout | standard static web layout |
| [trig-js](https://github.com/iDev-Games/Trig-JS) | BOOKMARK | MIT | 2D canvas trigonometry | standard UI |
| [united-carriers](https://unitedcarriers.com/) | BOOKMARK | site-terms | editorial typography scale research | the chosen route does not name this resource |
| [uptimerobot](https://uptimerobot.com/) | BOOKMARK | site-terms | the chosen route or the human named uptimerobot | always-on in the classify loop |
| [brag](https://github.com/latent-spaces/brag) | PROJECT_ONLY | unknown | ow-showcase after production-ready green ledger | design or implementation in progress |
| [karpathy-skills](https://github.com/multica-ai/andrej-karpathy-skills) | CATALOG | unknown | audit a focused engineering or learning skill from this collection | never dump-install; catalog only |

## Quarantined / Rejected Resources (Do Not Install) (26)

| Resource | Status | License | Use For | Skip When |
| --- | --- | --- | --- | --- |
| [addyosmani-agent-skills](https://github.com/addyosmani/agent-skills) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [affaan-ecc](https://github.com/affaan-m/ECC) | REJECTED | MIT | complex multi-stage task planning | never load into runtime; quarantined or refused |
| [agency-agents](https://github.com/msitarzewski/agency-agents) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [agentic-awesome-skills](https://github.com/sickn33/agentic-awesome-skills) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [agentic-seek](https://github.com/Fosowl/agenticSeek) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [anthropics-skills](https://github.com/anthropics/skills) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [awesome-claude-skills](https://github.com/ComposioHQ/awesome-claude-skills) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [awesome-cursor-skills](https://github.com/spencerpauly/awesome-cursor-skills) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [awesome-llm-apps](https://github.com/Shubhamsaboo/awesome-llm-apps) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [browser-use](https://github.com/browser-use/browser-use) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [crewai](https://github.com/crewaiinc/crewai) | REJECTED | MIT | Quarantined entry recording why CrewAI is not installed as Orchestra harness | never install globally as coding conductor |
| [dify](https://github.com/langgenius/dify) | REJECTED | Apache-2.0 | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [google-skills](https://github.com/google/skills) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [graft](https://github.com/trailhq/Graft) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [gsd-archived](https://github.com/gsd-build/get-shit-done) | REJECTED | unknown | human asked to install GSD or get-shit-done | never load into runtime; archived second conductor |
| [ibelick-ui-skills](https://github.com/ibelick/ui-skills) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [mem0](https://github.com/mem0ai/mem0) | REJECTED | Apache-2.0 | Quarantined entry recording why Mem0 stays off Orchestra agent memory | never install alongside Orchestra Brain; use project-scoped only inside third-party apps |
| [multipath](https://github.com/uditya-kumar/MultiPath) | REJECTED | MIT | Local multi-NIC bonding desktop utility (not part of Orchestra coding stack) | never load into Orchestra agent routing |
| [omniroute](https://github.com/diegosouzapw/OmniRoute) | REJECTED | MIT | operator self-hosting local gateway on localhost:20128/v1 | never load into runtime; quarantined or refused |
| [openhands](https://github.com/OpenHands/OpenHands) | REJECTED | MIT | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [ralph](https://github.com/snarktank/ralph) | REJECTED | MIT | story-by-story agent execution | never load into runtime; quarantined or refused |
| [ruflo](https://github.com/ruvnet/ruflo) | REJECTED | MIT | Quarantined entry recording why Ruflo is not installed as Orchestra runtime | never run as a second conductor over Orchestra |
| [spec-kit](https://github.com/github/spec-kit) | REJECTED | MIT | specification generation | never load into runtime; quarantined or refused |
| [tryguildly](https://www.tryguildly.com/) | REJECTED | site-terms | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [ui-ux-pro-max](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |
| [vane](https://github.com/ItzCrazyKns/Vane) | REJECTED | see-upstream | human asked to dump-install this refused resource | never load into runtime; quarantined or refused |

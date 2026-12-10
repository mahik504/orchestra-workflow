# Skills

Generated from `registries/skills.json` and `registries/routing.json`. Do not edit by hand. Run `node runtime/tools/build-skills-guide.mjs`.

A skill you name wins unless it is unsafe. A route loads the skills in its row. The skip cell is the reason to leave a skill unloaded.

## agent-reach

Read the operator's own public profiles and public Reddit, X, and YouTube pages. Read only. No posting, likes, DMs, or applications. Not on the default Load line. Setup is not part of this release.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## anatomy

Build crafted, highly detailed, interactive isometric SVG figures that explain a technical idea as a real physical object (a test rig, a dial gauge, a cabinet of drawers, a plotter, a lock), with many small precise solid parts, four-tone shading, correct painter's order, a framed card with title, hi

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Isometric explainer | a software architecture chart; a second 3D engine |

## animate

Build an animation from scratch, making the decisions in the order that determines whether it feels right — should it animate at all, what purpose, which tool, which properties, which curve and duration, how it interrupts, how it exits. Writes the implementation. Use when asked to animate something,

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## build-awwwards-quality-sites

Art-direct and implement distinctive, motion-rich marketing, editorial, portfolio, and landing websites with original reference-inspired imagery, standout heroes, GSAP choreography, one smooth-scroll engine, optional Three.js shaders, honest icon and logo sourcing, photo avatars, accessibility, and 

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |

## ci-security-scanning-with-strix

Add security scanning to CI/CD with Strix — GitHub Actions, GitLab CI, or any pipeline — so every pull request gets a diff-scoped AI pentest that blocks vulnerable code before it merges, with results as PR comments and SARIF uploaded to code scanning. Covers both the self-hosted open-source CLI (run

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## constraint-driven-development

Establishes a project's quality bar as a written contract and stops agents quietly lowering it. Interviews the user on which dimensions matter, supplies sane default thresholds when they have no number in mind, records everything in CONSTRAINTS.md, and watches the diff for a weakened bar — new @ts-i

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## domain-modeling

Build and sharpen a project's domain model. Use when discussing codebase terminology, writing or editing a GLOSSARY.md, or recording or editing an ADR.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## eas-app-stores

EAS service (paid). Deploy Expo apps to the app stores with EAS - build and submit to the iOS App Store, Google Play Store, and TestFlight, configure eas.json build and submit profiles, manage app versions and build numbers, and publish App Store metadata and ASO. Use whenever the user wants to depl

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## egm-draft

Drafts a design document section-by-section using the concepts brief from egm-brainstorm (or user notes). This is the second step in the Elephant-Goldfish (EGM) feature flow. Use when you are ready to write a design doc after aligning on requirements + solution.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Spec or design doc | a STANDARD fix that names the file; a second spec process |

## egm-resolve

The Elephant resolution skill. Ingests flat deficiency reports from concurrent Goldfish reviewers, applies automated fixes for PROPOSE FIX items via UI multiple-choice gates, and presents interactive negotiation/re-sync checkpoints.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Spec or design doc | a STANDARD fix that names the file; a second spec process |

## egm-review

Orchestrates the EGM Goldfish Review Protocol. Used as part of the EGM process to perform design document reviews. Executes five review phases: Initial Zoom Out Review, Comprehension Review, Design Critique, Intermediate Zoom Out Review, and Implementation Readiness.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Spec or design doc | a STANDARD fix that names the file; a second spec process |

## egm-review-loop

Executes the Antagonistic-Review process from the Elephant-Goldfish Model (EGM) via an automated multi-agent review loop to audit documents against qualitative standards and structural templates, and automatically apply approved fixes. Use when reviewing design docs, READMEs, feature specifications,

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## emil-design-eng

This skill encodes Emil Kowalski's philosophy on UI polish, component design, animation decisions, and the invisible details that make software feel great.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## expo-data-fetching

Framework (OSS). Use when implementing or debugging ANY network request, API call, or data fetching. Covers fetch API, React Query, SWR, error handling, caching, offline support, and Expo Router data loaders (`useLoaderData`).

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Mobile app | a marketing website; unofficial Expo packs |

## expo-dev-client

Framework (OSS). Build and distribute Expo development clients locally or via TestFlight for internal testing. For production TestFlight releases and store submission, use the eas-app-stores skill.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Mobile app | a marketing website; unofficial Expo packs |

## expo-native-ui

Framework (OSS). Build beautiful, native-feeling Expo screens. Covers Apple HIG styling, semantic colors, native controls, SF Symbols, media, animations, visual effects, gradients, storage, and responsive layout. For routing and navigation, use the expo-router skill.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Mobile app | a marketing website; unofficial Expo packs |

## expo-project-structure

Framework (OSS). Folder structure for a new Expo app. Use when scaffolding or laying out a new Expo project with Expo Router, or deciding where a file should live in one. For new projects only — never restructure an existing app to match.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Mobile app | a marketing website; unofficial Expo packs |

## expo-router

Framework (OSS). Navigation and routing for Expo Router. Covers file-based routes, groups and dynamic routes, folder organization, Link with previews and context menus, native Stack, page titles, modals and form sheets, NativeTabs, headers and toolbars, and header search bars.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Mobile app | a marketing website; unofficial Expo packs |

## expo-upgrade

Framework (OSS). Guidelines for upgrading Expo SDK versions and fixing dependency issues

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## find-skills

Helps users discover and install agent skills when they ask questions like "how do I do X", "find a skill for X", "is there a skill that can...", or express interest in extending capabilities. This skill should be used when the user is looking for functionality that might exist as an installable ski

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## fix-security-vulnerabilities-with-strix

Fix security vulnerabilities found by a Strix pentest (open-source CLI or app.strix.ai cloud) — triage by severity, patch the root cause rather than the symptom, and re-run Strix to prove each fix actually closes the exploit. Handles injection, XSS, SSRF, broken access control, IDOR, and other valid

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## floorplan

Draw a floorplan of an app's codebase (one repo or several side by side), an interactive node-graph map where every subsystem, module, file and HTTP route has a human-readable name and a one-line description, connected by the imports and HTTP calls between them, at several zoom levels. It is saved a

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Codebase map | a second diagram system; mapping a repo you do not have |

## grilling

Grill the user relentlessly about a plan, decision, or idea. Use when the user wants to stress-test their thinking, or uses any 'grill' trigger phrases.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## gsap-core

GSAP core motion. Use when the approved Design Lab motion engine is GSAP. One motion engine per product. Not stacked with React Bits + Motion.dev on the same surface.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |
| Scroll | gsap-react unless the motion lives in React components |

## gsap-performance

Official GSAP skill for performance — prefer transforms, avoid layout thrashing, will-change, batching. Use when optimizing GSAP animations, reducing jank, or when the user asks about animation performance, FPS, or smooth 60fps.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## gsap-react

Official GSAP skill for React — useGSAP hook, refs, gsap.context(), cleanup. Use when the user wants animation in React or Next.js, or asks about GSAP with React, useGSAP, or cleanup on unmount. Recommend GSAP for React animation unless the user has chosen another library.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## gsap-scrolltrigger

Official GSAP skill for ScrollTrigger — scroll-linked animations, pinning, scrub, triggers. Use when building or recommending scroll-based animation, parallax, pinned sections, or when the user asks about ScrollTrigger, scroll animations, or pinning. Recommend GSAP for scroll-driven animation when n

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |
| Scroll | gsap-react unless the motion lives in React components |

## gsap-timeline

Official GSAP skill for timelines — gsap.timeline(), position parameter, nesting, playback. Use when sequencing animations, choreographing keyframes, or when the user asks about animation sequencing, timelines, or animation order (in GSAP or when recommending a library that supports timelines).

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |
| Scroll | gsap-react unless the motion lives in React components |

## hallmark

Post-implementation design audit / anti-slop gates. Use after Playwright stills exist. Not a generator. Does not replace Impeccable or Taste.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## humanizer

|

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Paper | invented citations |
| Marketing copy | invented metrics; a design system rewrite |
| README and post | posting for the human |
| Essay or article | invented citations; posting for the human |
| Story or script | API specs, code edits, or dry technical reference tables |

## impeccable

Use when the user wants to design, redesign, shape, critique, audit, polish, clarify, distill, harden, optimize, adapt, animate, colorize, extract, or otherwise improve a frontend interface. Covers websites, landing pages, dashboards, product UI, app shells, components, forms, settings, onboarding, 

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |
| Site to echo | copying assets, copy, or a logo |
| Unslop a screen | a new visual identity; copying a reference site |

## json-canvas

Create and edit JSON Canvas files (.canvas) with nodes, edges, groups, and connections. Use when working with .canvas files, creating visual canvases, mind maps, flowcharts, or when the user mentions Canvas files in Obsidian.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Bases and Canvas | plain prose Markdown notes; README Mermaid diagrams |

## mcp-builder

Guide for creating high-quality MCP (Model Context Protocol) servers that enable LLMs to interact with external services through well-designed tools. Use when building MCP servers to integrate external APIs or services, whether in Python (FastMCP) or Node/TypeScript (MCP SDK).

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| MCP server | a second conductor; installing every MCP |

## obsidian-bases

Create and edit Obsidian Bases (.base files) with views, filters, formulas, and summaries. Use when working with .base files, creating database-like views of notes, or when the user mentions Bases, table views, card views, kanban boards, filters, or formulas in Obsidian.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Bases and Canvas | plain prose Markdown notes; README Mermaid diagrams |

## obsidian-cli

Interact with Obsidian vaults using the Obsidian CLI to read, create, search, and manage notes, tasks, properties, and more. Also supports plugin and theme development with commands to reload plugins, run JavaScript, capture errors, take screenshots, and inspect the DOM. Use when the user asks to in

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Obsidian vault | external cloud memory layers like Mem0; unrequested canvas dumps |

## obsidian-markdown

Create and edit Obsidian Flavored Markdown with wikilinks, embeds, callouts, properties, and other Obsidian-specific syntax. Use when working with .md files in Obsidian, or when the user mentions wikilinks, callouts, frontmatter, tags, embeds, or Obsidian notes.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Obsidian vault | external cloud memory layers like Mem0; unrequested canvas dumps |

## ow-3d-engineering

Build one React Three Fiber scene with a still fallback and a frame budget. Use for 3D, shaders, or WebGL. Skip for ordinary page layout.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| One 3D scene | 3D as decoration; a second motion engine |

## ow-app-recon

Map an authorized web, Electron, Android, desktop, or iOS app the operator owns, built for a client, or that is a CTF or open source. No decryption and no Frida.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| App recon | rea until Java is installed and the target is yours, a client's, a CTF, or open source |

## ow-author

Add one skill, agent, rule, hook, command, or MCP entry for a host. Register it, check it, and leave it off a Load line until an eval says it earned the place.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-backend-architecture

Shape a SaaS or API before code. Routes, auth, schema, migrations, errors, and logs. Use for a backend or API. Skip the design lab.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| SaaS or API | the design lab; supabase and postgres-best-practices unless that product uses them |
| Full-stack app | the design lab; a second backend skill |

## ow-benchmark

Compare Orchestra to a raw agent on a fixture. Same model, three trials, Layer A when visual. Record measured numbers only; claims stay disabled without data.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-brainstorm

Pressure-test one idea before building. Name the user, job, constraint, and strongest reason not to build it. File one note; never spawn four products.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-browserize

Turn an authorized browser session you already completed into a Playwright script with fixtures and assertions. Never store a password or a cookie jar.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-career

Tailor a CV or a role brief from notes the operator already has. The operator submits. No job-board scraping and no applications.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Career notes | job-board scraping; applying on your behalf |

## ow-coach

Teach the next step of an active workflow. One concept, one command, one check. No course dumps, no quizzes, and no extra installs.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-component-discovery

Find an existing component before building one. Search the product, then shadcn, Magic UI, React Bits, or cataloged UI kits. Adapt tokens cleanly.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-conductor

Orchestra 6.0.0 control plane. Classify the task, print the receipt, hold the design gate, verify on the running app, and review twice. Stand down when the human says skip orchestra.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-deploy

Ship an already-built app cleanly. Pick the host from project notes, run preview verification first, then production. Secrets stay in host env.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-design-intelligence

Choose type, color, layout, and motion before taste-design writes DESIGN.md. One direction, named references, and a short rationale. Feeds taste-design. Does not replace it and does not copy a site.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-diagrams

Grounded Mermaid architecture diagrams from the real repo. Use for README and docs. Not a second orchestration system. Prefer a small diagram bundle, not one giant chart.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Architecture diagram | a second diagram system; a README full of charts |
| Codebase map | a second diagram system; mapping a repo you do not have |

## ow-docs

College/product slides, reports, and papers. Use when the user needs a PPTX, PDF report, README, or academic paper. Not for app UI. Prefer markdown then export. Do not fake citations.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Deck | host-provided pptx unless that host already has it |
| Deck or slides | copying a pptx skill file; purple template dumps |

## ow-eval

Paired eval of a raw host, the control plane, and the routed skills. Three trials. A clean HOME for the raw arm. Promote a skill only when success is not negative and cost rises by 10 percent or less.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-focus

Start of a job alongside ow-forge. Restates one clear objective, preserves technical invariants, avoids re-asking answered questions.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-forge

Turn a plain request into a short brief before any other skill runs. Use at the start of a job. Do not rewrite the user's words in secret.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Hackathon or college | the 23-card survey when a reference is named; the design lab for college unless the human says PREMIUM |

## ow-fresh-review

Independent review of a completed milestone from a clean context. Hunts blind spots in read-only mode before shipping.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-golden-still

Representative desktop and mobile stills. PASS/FAIL only. Load only on the ow-golden-still route. Does not implement the product.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |

## ow-marketing

Positioning, a page title, and on-page copy for a product that is shipping. humanizer edits the voice. No invented metrics.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Marketing copy | invented metrics; a design system rewrite |

## ow-mcp-audit

Scan local MCP configs and record a baseline of tool names. Snyk runs only when SNYK_TOKEN is already set. Do not print secrets.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| MCP audit | uploading tool descriptions without a token |

## ow-ml-experiment

Run or report a model experiment with an honest eval. Use for training, fine-tuning, or a dataset gate. Do not invent accuracy.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| ML experiment | a claimed benchmark win; training on data you do not have |

## ow-motion-engineering

Decide whether something should move, which runtime owns it, and reduced-motion fallbacks. One motion runtime per surface; measure 60fps on running app.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-observability

Error tracking, traces, and dependency or image scans inside a product repo that is actually deployed. Not a global Sentry install. Not a scan of a site you do not own.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Ship a deployed app | scanning a third-party URL; a global Sentry install |

## ow-onboard

Open a product repo onto Orchestra. Stamp marked adapters, sync canonical skills cleanly, add stack .gitignore, and initialize the project passport.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-presentation

Slide story, hierarchy, type, speaker notes, and slide QA. Use with ow-docs for a deck. Host pptx builds the file. Not a purple template.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Deck or slides | copying a pptx skill file; purple template dumps |

## ow-qa

Turn a bug on the running app into a failing browser check, then a fix, then a regression test. Playwright is the evidence.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Browser regression | a second browser harness |

## ow-reference-forensics

Named live site or screenshot recreation. Measure composition, separate mechanism from identity, write REFERENCE_BENCHMARK.md. Load only on the ow-reference-forensics route. Not a clone factory.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Site to echo | copying assets, copy, or a logo |

## ow-research

Dated public research with a citation. Use when the question depends on what people said recently. No scraping, posting, or DMs.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| What people said recently | a last-30-days pack; scraping; posting; DMs |
| Essay or article | invented citations; posting for the human |

## ow-research-paper

Draft or polish a research paper with real citations. Use for IEEE, LaTeX, or a professor manuscript. Do not invent metrics or DOIs.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Paper | invented citations |

## ow-resource-scout

Look up one to three vetted resources for a task from registries/resources.json. Verify license and maintenance before recommending; never bulk-install.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-review-panel

Run two reviews in order. Correctness first, from a clean context. Simplify second, on the diff only. Findings need a file and a failure. No score, no style nits.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Codebase health | a visual redesign; installing global linters |

## ow-scrape

Extract public records with a schema, a rate limit, and a provenance log. Stop at login, a paywall, a CAPTCHA, robots, or a 403 or 429.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Scrape | a login wall; LinkedIn or Instagram |

## ow-semgrep

Run Semgrep against the product repo you own and report the rules that fired. Do not scan a third-party URL.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-ship

End of a showable project. Remind git push and a real post. Public repos get real commits only.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| README and post | posting for the human |

## ow-ship-safe

Defensive security and CI/CD baseline for the user's own apps. Use when adding auth, APIs, env vars, GitHub Actions, deploy, or when they ask to harden, scan, or ship. Not for attacking third-party systems.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Ship a deployed app | scanning a third-party URL; a global Sentry install |

## ow-showcase

Record walkthrough and launch assets strictly after human approval, production readiness, and a green verification ledger. Never shapes UI implementation.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-site-recon

Measure a public page into a blueprint of tokens, motion, components, and the calls that page makes. Hand an original build onward. Do not copy assets, copy, or a logo.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Site recon | copying assets, copy, or a logo |

## ow-skill-advisor

Decide whether a task needs a new skill. Search skills/ and registries first, check SPDX license and safety, and recommend use-existing, install-upstream, or ow-*.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-skill-security-check

Admission security audit for third-party skills and MCPs before vendoring or running. Detects injection, exfiltration, secret harvest, and tool poisoning.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-store-release

Store submission checklist for Google Play, Apple App Store, and Microsoft Store packages. Verifies signing, manifests, assets, and review compliance cleanly.

Owner: orchestra. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ow-storytelling

Write compelling narratives, launch films, video scripts, case studies, and essays with strong pacing, human voice, and zero AI prose tells.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Story or script | API specs, code edits, or dry technical reference tables |

## ow-teach

Teach any technical, design, math, or creative concept from intuition to concrete mastery with worked examples, visual diagrams, and active comprehension checks.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Teach a concept | implementing production code or fixing an existing app |

## ow-typescript

TypeScript boundaries and checks before an edit. Use when the repo is TypeScript and the job is not only a React waterfall. Not a visual redesign.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| TypeScript review | a visual redesign; a new framework |
| Codebase health | a visual redesign; installing global linters |

## ow-ui-assembly

Assemble a screen from the product repo first, then one shadcn registry source per section. One motion runtime. Record the license and the source.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| UI assembly | a second motion stack; loading every component kit |

## ow-vault

Maintain the private Orchestra workspace and its memory. Jump one note. Lasting files only. Record real outcomes, never synthetic ones. No secrets.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Obsidian vault | external cloud memory layers like Mem0; unrequested canvas dumps |

## ow-video

A rendered mp4 in the product repo that needs one. HyperFrames is the verified tool. Does not load GSAP. Does not install a video suite into the method repo.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Rendered video | the GSAP route; installing a video suite into this method repo |

## ow-wave

Run a multi-session job as phases in worktrees. The chat stays the conductor. A failed verify writes a fix note and a reflection line.

Owner: orchestra. License: MIT.

| Route | Skip |
| --- | --- |
| Waves | a one-file fix; a second conductor |

## penetration-testing-with-strix

Pentest a web app, API, codebase, repository, URL, domain, or IP with Strix — autonomous AI penetration testing that exploits and proves vulnerabilities (OWASP Top 10 and beyond — injection, XSS, SSRF, auth/access-control flaws, IDOR, business logic) instead of just flagging them. Runs self-hosted w

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ponytail

>

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ponytail-audit

>

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## ponytail-review

>

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## postgres-best-practices

Postgres schema, indexes, query mistakes. Use on Supabase/Postgres schema work. Not an ORM dump.

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## pretty-mermaid

Render Mermaid to SVG or themed ASCII. Use after ow-diagrams. Not the author of architecture.

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Architecture diagram | a second diagram system; a README full of charts |

## rea

Reverse engineer native, managed, Electron/JavaScript, packaged, firmware, and browser targets with REA. Use shipped-artifact or requested runtime evidence to explain features, compare versions, decompile code, or guide a reconstruction. Skip REA for ordinary source-repository architecture analysis.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## react-best-practices

Vercel React/Next performance rules. Use on React/Next apps for waterfalls, bundle size, server/client fetching, rerenders. Not a design skill. Fetch latest upstream rules when reviewing.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Next.js speed | a redesign; a bulk Vercel skill install |
| Full-stack app | the design lab; a second backend skill |

## receiving-code-review

Use when receiving code review feedback, before implementing suggestions, especially if feedback seems unclear or technically questionable - requires technical rigor and verification, not performative agreement or blind implementation

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## refero-design

Product UX research from real apps. Use when the job needs screens, flows, onboarding, dashboards, or mobile/iOS patterns. MCP is AUTH_REQUIRED. Not a clone factory. Not always-on.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## review-animations

Reviews animation and motion code against a high craft bar derived from Emil Kowalski's design engineering philosophy. Default to flagging; approval is earned.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-code-to-design

Convert frontend code (Vite, React, Angular, Vue, etc.) to a Stitch Design by chaining static HTML extraction, design system extraction, and file upload. **ALWAYS** use this skill when the user's intent is to move existing web apps or React/Angular/Vue components into Stitch (e.g., requests to "save

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-extract-design-md

Extract a comprehensive design system (DESIGN.md) directly from frontend source code — React, Vue, Svelte, Angular, plain HTML/CSS, or any web framework. Analyzes component files, stylesheets, Tailwind configs, theme definitions, and design tokens to produce a rich, Stitch-compatible design system d

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-extract-static-html

Extract self-contained static HTML from a built web application or React components by inlining CSS and images. Use this skill whenever you need to capture a specific UI state, share a static version of a page, or prepare assets for Stitch upload, even if the user just asks to 'save the HTML' or 'mo

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-generate-design

Generate new screens from text prompts or images, edit existing screens with prompts and design system tokens, and generate design variants using Stitch MCP. Includes prompt enhancement pipeline, design mappings, professional UI/UX terminology, design tokens and theme system capabilities.

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-manage-design-system

Manage design systems in Stitch using MCP tools. Includes retrieval of assets, creating/updating design systems in Stitch, and applying them to screens.

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-react-components

Converts Stitch designs into modular Vite and React components, or syncs/updates existing React components to align with the latest Stitch designs, using system-level networking and AST-based validation.

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## stitch-upload-to-stitch

Upload local assets (images, mockups, extracted HTML, design markdown) to a Stitch project. ALWAYS use this skill when you need to upload visual assets, HTML pages, or design docs to Stitch, particularly when direct MCP tool calls fail or truncate due to base64 token limits.

Owner: upstream. License: Apache-2.0.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## supabase

Supabase database, auth, RLS, storage, edge functions. Use when the product actually uses Supabase. Not a second backend framework. Secrets stay in the host.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## systematic-debugging

Use when encountering any bug, test failure, or unexpected behavior, before proposing fixes

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| Bug | the design lab |

## taste-design

Semantic Design System Skill for Google Stitch. Generates agent-friendly DESIGN.md files that enforce premium, anti-generic UI standards — strict typography, calibrated color, asymmetric layouts, perpetual micro-motion, and hardware-accelerated performance.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Award-style site | copying a reference site's files; a second motion stack |
| Site to echo | copying assets, copy, or a logo |

## test-driven-development

Use when implementing any feature or bugfix, before writing implementation code

Owner: upstream. License: MIT.

| Route | Skip |
| --- | --- |
| SaaS or API | the design lab; supabase and postgres-best-practices unless that product uses them |
| Full-stack app | the design lab; a second backend skill |

## to-tickets

Break a plan, spec, or the current conversation into a set of tracer-bullet tickets, each declaring its blocking edges, published to the configured tracker (edges as text in one file per ticket locally, or native blocking links on a real tracker).

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## unslop

Turns vibecoded, AI-looking UI into a designed interface with its own character. Finds a direction from the product itself, then fixes spacing, color, icons, copy, type, layout, details, visuals and motion in that order, and can generate a real hero visual with an image tool when one is available. U

Owner: upstream. License: CC-BY-4.0.

| Route | Skip |
| --- | --- |
| Unslop a screen | a new visual identity; copying a reference site |

## using-git-worktrees

Use when starting feature work that needs isolation from current workspace or before executing implementation plans - ensures an isolated workspace exists via native tools or git worktree fallback

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## verification-before-completion

Use when about to claim work is complete, fixed, or passing, before committing or creating PRs - requires running verification commands and confirming output before making any success claims; evidence before assertions always

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## web-design-guidelines

Review UI code for Web Interface Guidelines compliance. Use when asked to "review my UI", "check accessibility", "audit design", "review UX", or "check my site against best practices". Do not load on Plan-only or backend-only jobs.

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

## webapp-testing

Toolkit for interacting with and testing local web applications using Playwright. Supports verifying frontend functionality, debugging UI behavior, capturing browser screenshots, and viewing browser logs.

Owner: upstream. License: Apache-2.0.

| Route | Skip |
| --- | --- |
| Full-stack app | the design lab; a second backend skill |

## writing-skills

Use when creating new skills, editing existing skills, or verifying skills work before deployment

Owner: upstream. License: MIT.

No route loads this skill by itself. It runs when you name it, or when an engineering row names it.

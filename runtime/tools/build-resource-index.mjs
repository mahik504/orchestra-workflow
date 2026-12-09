// Generates docs/RESOURCES_INDEX.md from registries/resources.json, registries/skills.json, and registries/routing.json.
//   node runtime/tools/build-resource-index.mjs
import fs from 'node:fs';
import path from 'node:path';

const REPO = path.join(import.meta.dirname, '..', '..');
const resources = JSON.parse(fs.readFileSync(path.join(REPO, 'registries', 'resources.json'), 'utf8'));
const skills = JSON.parse(fs.readFileSync(path.join(REPO, 'registries', 'skills.json'), 'utf8')).skills || [];
const routing = JSON.parse(fs.readFileSync(path.join(REPO, 'registries', 'routing.json'), 'utf8')).routes || [];

const CATEGORY_MAP = [
  { key: 'obsidian', title: 'Obsidian & Knowledge Brain', test: (r) => hasCat(r, ['obsidian', 'wiki', 'knowledge_base', 'vault', 'templates']) },
  { key: 'ui', title: 'Frontend Design, UI Systems & Inspiration Galleries', test: (r) => hasCat(r, ['frontend_design', 'design_systems', 'ui_components', 'visual_research', 'art_reference', 'portfolio', 'inspiration', 'typography', 'design_md', 'design_lab', 'creative_tools', 'creative_coding', 'prompt_references']) },
  { key: 'webgl', title: '3D, WebGL, Shaders, Motion & Icons', test: (r) => hasCat(r, ['webgl', '3d', 'motion', 'animation', 'shaders', 'icons', 'interactions', 'micro_interactions']) },
  { key: 'security', title: 'Security, Audits & Secret Hygiene', test: (r) => hasCat(r, ['security', 'auditing', 'pentesting', 'secrets', 'mcp_audit', 'mcp']) },
  { key: 'backend', title: 'Backend, TypeScript, Code Health & Architecture', test: (r) => hasCat(r, ['backend', 'typescript', 'code_health', 'code_review', 'static_analysis', 'diagrams', 'orchestration', 'workflow_engine', 'context_engineering', 'evaluation', 'developer_tools', 'testing', 'qa', 'git', 'scaffolding']) },
  { key: 'mobile', title: 'Mobile, Android & iOS Tooling', test: (r) => hasCat(r, ['mobile', 'android', 'ios', 'swift', 'reverse_engineering']) },
  { key: 'docs_ml', title: 'Docs, Research Papers, ML, Search, Voice & Video', test: (r) => hasCat(r, ['research_paper', 'presentations', 'docs', 'ml', 'rag', 'search', 'ocr', 'voice', 'tts', 'video', 'motion_graphics', 'audio', 'research', 'osint', 'nlp', 'career', 'simulation']) },
];

function hasCat(row, targets) {
  const hay = new Set([...(row.category || []), ...(row.routing_tags || [])].map((s) => String(s).toLowerCase()));
  return targets.some((t) => hay.has(t));
}

function escapeCell(str) {
  return String(str || '').replace(/\|/g, '\\|').replace(/\r?\n/g, ' ').trim();
}

const byStatus = new Map();
for (const r of resources) {
  byStatus.set(r.status, (byStatus.get(r.status) || 0) + 1);
}

const assigned = new Set();
const sections = new Map(CATEGORY_MAP.map((c) => [c.key, []]));
sections.set('rejected', []);
sections.set('other', []);

for (const row of resources) {
  if (row.status === 'REJECTED') {
    sections.get('rejected').push(row);
    assigned.add(row.id);
    continue;
  }
  let placed = false;
  for (const cat of CATEGORY_MAP) {
    if (cat.test(row)) {
      sections.get(cat.key).push(row);
      assigned.add(row.id);
      placed = true;
      break;
    }
  }
  if (!placed) {
    sections.get('other').push(row);
  }
}

const lines = [
  '# Orchestra Resources Index',
  '',
  'Generated from `registries/resources.json`, `registries/skills.json`, and `registries/routing.json`. Do not edit by hand; run `node runtime/tools/build-resource-index.mjs`.',
  '',
  'Use this directory to discover vetted skills, CLI analyzers, UI/3D/icon/motion galleries, Obsidian tools, voice/video generators, mobile harnesses, and quarantined packs without dumping raw JSON into your context window.',
  '',
  `- **Canonical skills:** ${skills.length} ([details](skills.md))`,
  `- **Routing jobs:** ${routing.length} ([route table](ROUTING.md))`,
  `- **Cataloged resources:** ${resources.length} (${[...byStatus.entries()].map(([k, v]) => `${k}: ${v}`).join(', ')})`,
  '',
  '## How Agents Use This Index',
  '',
  '1. Let `ow-conductor` match the job in `docs/ROUTING.md` before loading any extra tool.',
  '2. Check `ACTIVE` or `CURATED_OPTIONAL` items first; keep `PROJECT_ONLY` / `on_demand_cli` scoped strictly to the target project.',
  '3. Consult `BOOKMARK` / `REFERENCE` inspiration links during research and `DESIGN.md` synthesis; never copy assets or brand identities verbatim.',
  '4. Respect `REJECTED` entries — never install second conductors or global skill dumps.',
  '',
];

function emitTable(title, list) {
  if (!list.length) return;
  const sorted = [...list].sort((a, b) => {
    const rank = { ACTIVE: 0, CORE: 1, CURATED_OPTIONAL: 2, REFERENCE: 3, BOOKMARK: 4, PROJECT_ONLY: 5, CATALOG: 6, AUTH_REQUIRED: 7, REJECTED: 8 };
    const ra = rank[a.status] ?? 6;
    const rb = rank[b.status] ?? 6;
    return ra !== rb ? ra - rb : a.id.localeCompare(b.id);
  });
  lines.push(`## ${title} (${sorted.length})`, '');
  lines.push('| Resource | Status | License | Use For | Skip When |');
  lines.push('| --- | --- | --- | --- | --- |');
  for (const r of sorted) {
    const label = `[${escapeCell(r.id)}](${r.canonical_url})`;
    const useFor = escapeCell(r.problem_solved || (r.trigger_conditions && r.trigger_conditions[0]) || r.rationale || r.name);
    const skipWhen = escapeCell((r.skip_conditions && r.skip_conditions[0]) || 'Unrelated tasks');
    const lic = escapeCell(r.license || 'unspecified');
    lines.push(`| ${label} | ${escapeCell(r.status)} | ${lic} | ${useFor} | ${skipWhen} |`);
  }
  lines.push('');
}

for (const cat of CATEGORY_MAP) {
  emitTable(cat.title, sections.get(cat.key));
}
emitTable('Additional Utilities & References', sections.get('other'));
emitTable('Quarantined / Rejected Resources (Do Not Install)', sections.get('rejected'));

const outPath = path.join(REPO, 'docs', 'RESOURCES_INDEX.md');
fs.writeFileSync(outPath, lines.join('\n'));
console.log(`wrote ${outPath} (${resources.length} resources)`);

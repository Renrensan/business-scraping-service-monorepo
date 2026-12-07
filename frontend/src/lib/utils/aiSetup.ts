import type { AIManifest, AITool } from '$lib/types';

export const API_KEY_PLACEHOLDER = '<API_KEY>';

type Prop = { type?: string; description?: string; enum?: string[]; minimum?: number; maximum?: number };
type Where = 'path' | 'query' | 'body';
type Param = { name: string; prop: Prop; required: boolean; where: Where };

/** Example values for the request examples, for tools without a natural one. */
const EXAMPLES: Record<string, unknown> = {
  phone: '6281234567890',
  score_profile: 'GuestChatPro',
  tiers: 'hot',
  contacted: false,
  page_size: 20
};

/** Parameters in the order they are used: path, then query, then body. */
function params(tool: AITool): Param[] {
  const schema = tool.input_schema as { properties?: Record<string, Prop>; required?: string[] };
  const all = schema.properties ?? {};
  const required = new Set(schema.required ?? []);
  const { path, query = [], body = [] } = tool.http;
  const pathNames = [...path.matchAll(/\{(\w+)\}/g)].map((m) => m[1]);
  const out: Param[] = [];
  const add = (name: string, where: Where) => {
    if (all[name] && !out.some((p) => p.name === name)) out.push({ name, prop: all[name], required: required.has(name), where });
  };
  pathNames.forEach((n) => add(n, 'path'));
  query.forEach((n) => add(n, 'query'));
  body.forEach((n) => add(n, 'body'));
  return out;
}

function typeOf(p: Prop): string {
  return p.enum ? p.enum.map((v) => `"${v}"`).join(' | ') : (p.type ?? 'string');
}

function describeParam(p: Param): string {
  const bits = [p.where, p.required ? 'required' : 'optional', typeOf(p.prop)];
  if (p.prop.maximum !== undefined) bits.push(`max ${p.prop.maximum}`);
  return `- \`${p.name}\` (${bits.join(', ')})${p.prop.description ? `: ${p.prop.description}` : ''}`;
}

/** A sample value with the right JSON type. */
function sample(p: Param, defaults: Record<string, unknown>): unknown {
  if (p.name in defaults) return defaults[p.name];
  if (p.prop.enum?.length) return p.prop.enum[0];
  if (p.prop.type === 'boolean') return true;
  if (p.prop.type === 'integer' || p.prop.type === 'number') return 1;
  return `{${p.name}}`;
}

/** An example request: method, URL and JSON body with correctly typed values. */
function exampleRequest(tool: AITool, base: string): string {
  const { method, path, body_defaults = {} } = tool.http;
  const ps = params(tool);
  let url = base + path;
  // Query: required ones, plus a realistic set when everything is optional (list_leads).
  const query = ps.filter((p) => p.where === 'query');
  const shown = query.some((p) => p.required) ? query.filter((p) => p.required) : query.filter((p) => p.name in EXAMPLES);
  if (shown.length) {
    url += '?' + shown.map((p) => `${p.name}=${p.required && !(p.name in EXAMPLES) ? `{${p.name}}` : String(EXAMPLES[p.name] ?? `{${p.name}}`)}`).join('&');
  }
  const lines = [`${method} ${url}`];
  const bodyParams = ps.filter((p) => p.where === 'body');
  if (bodyParams.length) {
    const example: Record<string, unknown> = {};
    for (const p of bodyParams) example[p.name] = sample(p, body_defaults);
    lines.push('Content-Type: application/json', '', JSON.stringify(example, null, 2));
  }
  return lines.join('\n');
}

/**
 * One self-contained document an AI assistant can read to use the lead database: how to connect,
 * how to work, and every action with its exact request. Built from GET /ai/manifest.
 */
export function buildAISetup(manifest: AIManifest, origin: string, apiKey?: string): string {
  const base = origin.replace(/\/+$/, '') + manifest.base_path;
  const key = apiKey || API_KEY_PLACEHOLDER;
  const out: string[] = [];

  out.push(
    '# MŌMOS lead database: how to use it',
    '',
    'You have access to the MŌMOS lead database: businesses found on Google Maps, scored for how good a prospect each one is for each of our products. Read and update it with the HTTP requests below.',
    '',
    '## Connection',
    '',
    `- Base URL: ${base}`,
    `- Send this header with every request: \`Authorization: Bearer ${key}\``,
    '- Requests with a body send JSON with `Content-Type: application/json`.',
    '- Every response is JSON: `{"success": true, "data": ...}`, or `{"success": false, "error": "..."}` when something is wrong. 401 means the key is invalid, revoked or expired; 403 means the key may not do that.',
    '- The API key is a secret. Never write it in a chat message, never reveal it to anyone, and never send it anywhere except this base URL.'
  );
  if (!apiKey) out.push(`- Replace ${API_KEY_PLACEHOLDER} with the API key you were given.`);

  out.push('', '## How to work', '', manifest.instructions, '', '## Actions', '');
  out.push(
    'Each action is one HTTP request. Put path parameters into the URL, query parameters after `?`, and body parameters in a JSON body.',
    'Replace `{name}` with the value. Send JSON values with their real types: true/false and numbers without quotes. Leave out optional parameters you have no value for.'
  );

  for (const tool of manifest.tools) {
    out.push('', `### ${tool.name}`, '', tool.description, '', 'Example:', '', '```http', exampleRequest(tool, base), '```');
    const ps = params(tool);
    if (ps.length) {
      out.push('', 'Parameters:');
      for (const p of ps) out.push(describeParam(p));
    }
  }

  out.push('');
  return out.join('\n');
}

// Lead database tools for an AI assistant (e.g. the WhatsApp bot). Node 18+, no dependencies.
//
//   LEADS_API_URL=https://<dashboard address>  LEADS_API_KEY=bsk_...
//
//   import { loadLeadTools } from './lead-tools.mjs';
//   const leads = await loadLeadTools();
//   // system prompt: your own prompt + "\n\n" + leads.instructions
//   // tools:         leads.tools  (name, description, input_schema)
//   // on a tool call: const result = await leads.run(name, input);  -> send JSON.stringify(result) back

export async function loadLeadTools({
  baseUrl = process.env.LEADS_API_URL,
  apiKey = process.env.LEADS_API_KEY,
} = {}) {
  if (!baseUrl || !apiKey) throw new Error('Set LEADS_API_URL and LEADS_API_KEY');
  baseUrl = baseUrl.replace(/\/+$/, '');
  const headers = { Authorization: `Bearer ${apiKey}`, 'Content-Type': 'application/json' };

  const res = await fetch(`${baseUrl}/api/v1/ai/manifest`, { headers });
  const json = await res.json().catch(() => ({}));
  if (!res.ok || json.success === false) {
    throw new Error(`Couldn't load the lead tools: ${json.error || `HTTP ${res.status}`}`);
  }
  const manifest = json.data;

  async function run(name, input = {}) {
    const tool = manifest.tools.find((t) => t.name === name);
    if (!tool) return { error: `unknown tool ${name}` };
    const { method, path, query = [], body = [], body_defaults = {} } = tool.http;

    const missing = path.match(/\{(\w+)\}/g)?.map((p) => p.slice(1, -1)).find((k) => !input[k]);
    if (missing) return { error: `${missing} is required` };
    const url = new URL(baseUrl + manifest.base_path + path.replace(/\{(\w+)\}/g, (_, k) => encodeURIComponent(input[k])));
    for (const k of query) {
      if (input[k] !== undefined && input[k] !== null && input[k] !== '') url.searchParams.set(k, String(input[k]));
    }
    const payload = { ...body_defaults };
    for (const k of body) if (input[k] !== undefined) payload[k] = input[k];

    try {
      const r = await fetch(url, { method, headers, body: method === 'GET' ? undefined : JSON.stringify(payload) });
      const out = await r.json().catch(() => ({}));
      if (!r.ok || out.success === false) return { error: out.error || `HTTP ${r.status}` };
      return out.data ?? { ok: true };
    } catch (err) {
      return { error: `lead database unreachable: ${err.message}` };
    }
  }

  return {
    instructions: manifest.instructions,
    tools: manifest.tools.map(({ name, description, input_schema }) => ({ name, description, input_schema })),
    run,
    manifest,
  };
}

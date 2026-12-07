<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api/client';
  import { toast } from 'svelte-sonner';
  import ApiKeysCard from '$lib/components/ApiKeysCard.svelte';
  import type { AIManifest } from '$lib/types';
  import { Bot, Copy, Download, PlugZap, CheckCircle2, XCircle } from 'lucide-svelte';

  const EXAMPLE_FILE = '/ai-connect/lead-tools.mjs';

  let manifest = $state.raw<AIManifest | null>(null);
  let example = $state('');
  let origin = $state('');
  let testKey = $state('');
  let testing = $state(false);
  let testResult = $state<{ ok: boolean; text: string } | null>(null);

  const apiBase = $derived(`${origin}/api/v1`);
  const envBlock = $derived(`LEADS_API_URL=${origin}\nLEADS_API_KEY=bsk_...   # from "New key" below`);
  const toolsJSON = $derived(
    manifest ? JSON.stringify(manifest.tools.map(({ name, description, input_schema }) => ({ name, description, input_schema })), null, 2) : ''
  );

  async function copy(text: string, what: string) {
    try {
      await navigator.clipboard.writeText(text);
      toast.success(`${what} copied`);
    } catch {
      toast.error("Couldn't copy: select the text and copy it by hand");
    }
  }

  function downloadManifest() {
    if (!manifest) return;
    const blob = new Blob([JSON.stringify(manifest, null, 2)], { type: 'application/json' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = 'lead-tools-manifest.json';
    a.click();
    URL.revokeObjectURL(a.href);
  }

  // Calls the API exactly as the bot will: with the key, without this browser's login.
  async function testConnection() {
    const key = testKey.trim();
    if (!key) return;
    testing = true;
    testResult = null;
    try {
      const headers = { Authorization: `Bearer ${key}` };
      const me = await fetch('/api/v1/auth/me', { headers, credentials: 'omit' });
      const meJson = await me.json().catch(() => ({}));
      if (!me.ok || meJson.success === false || !meJson.data?.apiKey) {
        testResult = { ok: false, text: meJson.error || (me.ok ? "That isn't an API key" : `HTTP ${me.status}`) };
        return;
      }
      const m = await fetch('/api/v1/ai/manifest', { headers, credentials: 'omit' });
      const k = meJson.data.apiKey;
      testResult = m.ok
        ? { ok: true, text: `Works: "${k.name}" (${k.access === 'read' ? 'read-only' : 'read & write'}), acting as ${meJson.data.username}. It can load the instructions and tools.` }
        : { ok: false, text: `The key works but can't load the instructions and tools (HTTP ${m.status})` };
    } catch {
      testResult = { ok: false, text: "Couldn't reach the API" };
    } finally {
      testing = false;
    }
  }

  onMount(async () => {
    origin = window.location.origin;
    try {
      manifest = await api.get<AIManifest>('/api/v1/ai/manifest');
    } catch {
      // the API client already showed the error
    }
    try {
      const r = await fetch(EXAMPLE_FILE);
      if (r.ok) example = await r.text();
    } catch {
      // the example is optional
    }
  });

  const card = 'bg-zinc-950 border border-zinc-800 rounded-2xl p-6 shadow-sm space-y-4';
  const pre = 'px-4 py-3 bg-black border border-zinc-800 rounded-xl text-[11px] leading-relaxed text-zinc-300 overflow-x-auto whitespace-pre';
  const smallBtn = 'px-2.5 py-1.5 rounded-lg border border-zinc-800 text-zinc-300 hover:text-white text-xs flex items-center gap-1 cursor-pointer';
</script>

<div class="max-w-4xl mx-auto space-y-6">
  <div class="pb-2 border-b border-zinc-900">
    <h1 class="text-2xl font-display font-light text-white tracking-[-0.04em] flex items-center gap-2"><Bot class="w-5 h-5 text-zinc-400" /> AI Connect</h1>
    <p class="text-xs text-zinc-500 mt-0.5">Let an AI assistant, such as the staff WhatsApp bot, look up and update leads through the API.</p>
  </div>

  <!-- How it works -->
  <div class={card}>
    <h2 class="text-base font-medium text-white">How to connect</h2>
    <ol class="grid sm:grid-cols-3 gap-3 text-xs">
      <li class="p-4 rounded-xl bg-black border border-zinc-800 space-y-1">
        <div class="text-[11px] text-zinc-500 uppercase tracking-wider font-semibold">1 · Make a key</div>
        <div class="text-zinc-300">One per bot or staff member, under <span class="text-white">API keys</span> below. Copy it when it's shown.</div>
      </li>
      <li class="p-4 rounded-xl bg-black border border-zinc-800 space-y-1">
        <div class="text-[11px] text-zinc-500 uppercase tracking-wider font-semibold">2 · Configure the bot</div>
        <div class="text-zinc-300">Give the bot's tool code the address and key below, in whatever way it takes settings. Keep the key out of the AI's prompt.</div>
      </li>
      <li class="p-4 rounded-xl bg-black border border-zinc-800 space-y-1">
        <div class="text-[11px] text-zinc-500 uppercase tracking-wider font-semibold">3 · Give the AI its tools</div>
        <div class="text-zinc-300">Add the <span class="text-white">instructions</span> to its system prompt and register the <span class="text-white">tools</span>, or use the ready-made file at the bottom, which does both.</div>
      </li>
    </ol>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div class="text-xs text-zinc-400">Bot settings <span class="text-zinc-600">(environment variables shown; a config file or settings screen works the same)</span></div>
        <button class={smallBtn} onclick={() => copy(envBlock, 'Settings')}><Copy class="w-3.5 h-3.5" /> Copy</button>
      </div>
      <pre class={pre}>{envBlock}</pre>
      <div class="text-[11px] text-zinc-500">
        API base: <span class="font-mono text-zinc-300">{apiBase}</span> · header <span class="font-mono text-zinc-300">Authorization: Bearer bsk_…</span> ·
        instructions and tools: <span class="font-mono text-zinc-300">GET {apiBase}/ai/manifest</span>
      </div>
    </div>
  </div>

  <ApiKeysCard />

  <!-- Test a key -->
  <div class={card}>
    <h2 class="text-base font-medium text-white flex items-center gap-2"><PlugZap class="w-4 h-4 text-zinc-400" /> Test a key</h2>
    <p class="text-xs text-zinc-500">Checks a key the way the bot will use it. The key is only sent to this server and isn't saved.</p>
    <form onsubmit={(e) => { e.preventDefault(); testConnection(); }} class="flex gap-2 text-xs">
      <input bind:value={testKey} type="password" autocomplete="off" placeholder="bsk_…" class="flex-1 px-3 py-2 bg-black border border-zinc-800 rounded-xl text-white placeholder-zinc-600 font-mono" />
      <button type="submit" disabled={testing || !testKey.trim()} class="px-3 py-2 rounded-xl bg-white text-black font-semibold disabled:opacity-50 cursor-pointer">{testing ? 'Testing…' : 'Test'}</button>
    </form>
    {#if testResult}
      <div class="text-xs flex items-start gap-1.5 {testResult.ok ? 'text-emerald-300' : 'text-red-300'}">
        {#if testResult.ok}<CheckCircle2 class="w-4 h-4 shrink-0" />{:else}<XCircle class="w-4 h-4 shrink-0" />{/if}
        {testResult.text}
      </div>
    {/if}
  </div>

  <!-- Instructions -->
  <div class={card}>
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-base font-medium text-white">Instructions for the AI</h2>
        <p class="text-xs text-zinc-500 mt-0.5">Add this to the bot's system prompt, after its own personality and product prompt. The product list comes from your scoring profiles.</p>
      </div>
      {#if manifest}
        {@const text = manifest.instructions}
        <button class={smallBtn} onclick={() => copy(text, 'Instructions')}><Copy class="w-3.5 h-3.5" /> Copy</button>
      {/if}
    </div>
    {#if manifest}
      <pre class="{pre} whitespace-pre-wrap max-h-96 overflow-y-auto">{manifest.instructions}</pre>
    {:else}
      <div class="text-xs text-zinc-500">Loading…</div>
    {/if}
  </div>

  <!-- Tools -->
  <div class={card}>
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-base font-medium text-white">Tools</h2>
        <p class="text-xs text-zinc-500 mt-0.5">Each tool is one API call. The JSON works as Claude tool definitions; for OpenAI, use <span class="font-mono">input_schema</span> as <span class="font-mono">parameters</span>.</p>
      </div>
      {#if manifest}
        <div class="flex gap-2 shrink-0">
          <button class={smallBtn} onclick={() => copy(toolsJSON, 'Tools JSON')}><Copy class="w-3.5 h-3.5" /> Copy JSON</button>
          <button class={smallBtn} onclick={downloadManifest}><Download class="w-3.5 h-3.5" /> Manifest</button>
        </div>
      {/if}
    </div>
    {#if manifest}
      <div class="divide-y divide-zinc-900 text-xs">
        {#each manifest.tools as t (t.name)}
          <div class="py-2.5 space-y-0.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-mono text-white">{t.name}</span>
              <span class="font-mono text-[10px] text-zinc-500">{t.http.method} {t.http.path}</span>
            </div>
            <div class="text-zinc-400">{t.description}</div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Example code -->
  <div class={card}>
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="text-base font-medium text-white">Ready-made code (Node.js)</h2>
        <p class="text-xs text-zinc-500 mt-0.5">Drop this file into the bot. It downloads the instructions and tools with the key and runs the AI's tool calls.</p>
      </div>
      <div class="flex gap-2 shrink-0">
        {#if example}<button class={smallBtn} onclick={() => copy(example, 'Code')}><Copy class="w-3.5 h-3.5" /> Copy</button>{/if}
        <a href={EXAMPLE_FILE} download class={smallBtn}><Download class="w-3.5 h-3.5" /> Download</a>
      </div>
    </div>
    {#if example}<pre class="{pre} max-h-96 overflow-y-auto">{example}</pre>{/if}
  </div>
</div>

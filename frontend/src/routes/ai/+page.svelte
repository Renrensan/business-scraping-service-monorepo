<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api/client';
  import { toast } from 'svelte-sonner';
  import ApiKeysCard from '$lib/components/ApiKeysCard.svelte';
  import type { AIManifest } from '$lib/types';
  import { buildAISetup, API_KEY_PLACEHOLDER } from '$lib/utils/aiSetup';
  import { Bot, Copy, Download, PlugZap, CheckCircle2, XCircle, FileText, Code2 } from 'lucide-svelte';

  const EXAMPLE_FILE = '/ai-connect/lead-tools.mjs';

  let manifest = $state.raw<AIManifest | null>(null);
  let example = $state('');
  let origin = $state('');
  let testKey = $state('');
  let testing = $state(false);
  let testResult = $state<{ ok: boolean; text: string } | null>(null);

  const apiBase = $derived(`${origin}/api/v1`);
  const setup = $derived(manifest && origin ? buildAISetup(manifest, origin) : '');
  const setupFor = (key: string) => (manifest ? buildAISetup(manifest, origin, key) : '');

  async function copy(text: string, what: string) {
    try {
      await navigator.clipboard.writeText(text);
      toast.success(`${what} copied`);
    } catch {
      toast.error("Couldn't copy: select the text and copy it by hand");
    }
  }

  function download(text: string, filename: string, type: string) {
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob([text], { type }));
    a.download = filename;
    a.click();
    URL.revokeObjectURL(a.href);
  }

  // Calls the API exactly as the AI will: with the key, without this browser's login.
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
      const k = meJson.data.apiKey;
      testResult = {
        ok: true,
        text: `Works: "${k.name}" (${k.access === 'read' ? 'read-only' : 'read & write'}), acting as ${meJson.data.username}.`
      };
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
    <p class="text-xs text-zinc-500 mt-0.5">Let an AI assistant, such as the staff WhatsApp bot, look up and update leads.</p>
  </div>

  <!-- The one thing to give the AI -->
  <div class={card}>
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div class="max-w-xl">
        <h2 class="text-base font-medium text-white flex items-center gap-2"><FileText class="w-4 h-4 text-zinc-400" /> Export for your AI</h2>
        <p class="text-xs text-zinc-500 mt-1">
          One document with everything the AI needs: the address, how to sign in, how to work with leads, and every action with its exact request.
          Give it to the AI as part of its instructions.
        </p>
        <p class="text-xs text-zinc-500 mt-1">
          It contains <span class="font-mono text-zinc-300">{API_KEY_PLACEHOLDER}</span> where the key goes. Create a key below and use
          <span class="text-zinc-300">Copy AI setup with this key</span> to get it filled in.
        </p>
      </div>
      <div class="flex gap-2 shrink-0">
        <button disabled={!setup} onclick={() => copy(setup, 'AI setup')} class="px-3 py-2 rounded-xl bg-white text-black text-xs font-semibold flex items-center gap-1.5 disabled:opacity-50 cursor-pointer">
          <Copy class="w-3.5 h-3.5" /> Copy AI setup
        </button>
        <button disabled={!setup} onclick={() => download(setup, 'momos-ai-setup.md', 'text/markdown')} class="{smallBtn} disabled:opacity-50">
          <Download class="w-3.5 h-3.5" /> .md
        </button>
      </div>
    </div>
    {#if setup}
      <details class="text-xs">
        <summary class="cursor-pointer text-zinc-400 hover:text-white select-none">Preview</summary>
        <pre class="{pre} whitespace-pre-wrap max-h-[28rem] overflow-y-auto mt-2">{setup}</pre>
      </details>
    {:else}
      <div class="text-xs text-zinc-500">Loading…</div>
    {/if}
  </div>

  <ApiKeysCard {setupFor} />

  <!-- Test a key -->
  <div class={card}>
    <h2 class="text-base font-medium text-white flex items-center gap-2"><PlugZap class="w-4 h-4 text-zinc-400" /> Test a key</h2>
    <p class="text-xs text-zinc-500">Checks a key the way the AI will use it. The key is only sent to this server and isn't saved.</p>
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

  <!-- For whoever writes the bot's code -->
  <details class={card}>
    <summary class="cursor-pointer select-none list-none flex items-center gap-2 text-base font-medium text-white">
      <Code2 class="w-4 h-4 text-zinc-400" /> For developers
      <span class="text-xs font-normal text-zinc-500">API base, tool definitions and ready-made code</span>
    </summary>

    <div class="space-y-5 pt-2 text-xs">
      <div class="text-zinc-400 space-y-1">
        <div>API base: <span class="font-mono text-zinc-200">{apiBase}</span></div>
        <div>Header: <span class="font-mono text-zinc-200">Authorization: Bearer bsk_…</span></div>
        <div>Instructions and tools as JSON: <span class="font-mono text-zinc-200">GET {apiBase}/ai/manifest</span> (works with any key)</div>
      </div>

      {#if manifest}
        {@const m = manifest}
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <div class="text-zinc-300 font-medium">Tools</div>
            <div class="flex gap-2">
              <button class={smallBtn} onclick={() => copy(JSON.stringify(m.tools, null, 2), 'Tools JSON')}><Copy class="w-3.5 h-3.5" /> Copy JSON</button>
              <button class={smallBtn} onclick={() => download(JSON.stringify(m, null, 2), 'momos-ai-manifest.json', 'application/json')}><Download class="w-3.5 h-3.5" /> Manifest</button>
            </div>
          </div>
          <div class="divide-y divide-zinc-900">
            {#each m.tools as t (t.name)}
              <div class="py-2 space-y-0.5">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-white">{t.name}</span>
                  <span class="font-mono text-[10px] text-zinc-500">{t.http.method} {t.http.path}</span>
                </div>
                <div class="text-zinc-400">{t.description}</div>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <div class="space-y-2">
        <div class="flex items-center justify-between gap-4">
          <div>
            <div class="text-zinc-300 font-medium">Ready-made code (Node.js)</div>
            <div class="text-zinc-500">For bots whose code makes the calls: the AI gets the instructions and tools but never sees the key.</div>
          </div>
          <div class="flex gap-2 shrink-0">
            {#if example}<button class={smallBtn} onclick={() => copy(example, 'Code')}><Copy class="w-3.5 h-3.5" /> Copy</button>{/if}
            <a href={EXAMPLE_FILE} download class={smallBtn}><Download class="w-3.5 h-3.5" /> Download</a>
          </div>
        </div>
        {#if example}<pre class="{pre} max-h-80 overflow-y-auto">{example}</pre>{/if}
      </div>
    </div>
  </details>
</div>

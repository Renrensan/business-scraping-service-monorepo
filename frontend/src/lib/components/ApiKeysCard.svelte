<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api/client';
  import { toast } from 'svelte-sonner';
  import type { ApiKey, ApiKeyAccess, CreatedApiKey } from '$lib/types';
  import { KeySquare, Plus, Copy, Check, Ban, FileText } from 'lucide-svelte';

  /** Builds the AI setup document with a given key filled in (AI Connect page). */
  let { setupFor }: { setupFor?: (key: string) => string } = $props();

  const EXPIRY_OPTIONS = [
    { days: 30, label: '30 days' },
    { days: 90, label: '90 days' },
    { days: 365, label: '1 year' },
    { days: 0, label: 'Never' }
  ];

  let keys = $state.raw<ApiKey[]>([]);
  let creating = $state(false);
  let name = $state('');
  let access = $state<ApiKeyAccess>('read_write');
  let expiresInDays = $state(90);
  let busy = $state(false);
  let created = $state<CreatedApiKey | null>(null);
  let copied = $state(false);

  const apiBase = $derived(typeof window === 'undefined' ? '' : `${window.location.origin}/api/v1`);
  const fmt = (s?: string) => (s ? new Date(s).toLocaleString() : 'never');
  const day = (s?: string) => (s ? new Date(s).toLocaleDateString() : 'never');

  function keyStatus(k: ApiKey): 'active' | 'revoked' | 'expired' {
    if (k.revoked_at) return 'revoked';
    if (k.expires_at && new Date(k.expires_at) <= new Date()) return 'expired';
    return 'active';
  }

  async function load() {
    try {
      keys = (await api.get<ApiKey[]>('/api/v1/api-keys')) || [];
    } catch {
      // the API client already showed the error
    }
  }

  async function create() {
    try {
      busy = true;
      created = await api.post<CreatedApiKey>('/api/v1/api-keys', { name: name.trim(), access, expires_in_days: expiresInDays });
      copied = false;
      name = '';
      creating = false;
      await load();
    } catch {
      // the API client already showed the error
    } finally {
      busy = false;
    }
  }

  async function copyKey() {
    if (!created) return;
    try {
      await navigator.clipboard.writeText(created.key);
      copied = true;
      toast.success('Key copied');
    } catch {
      toast.error("Couldn't copy: select the key and copy it by hand");
    }
  }

  async function copySetup() {
    if (!created || !setupFor) return;
    const text = setupFor(created.key);
    if (!text) return;
    try {
      await navigator.clipboard.writeText(text);
      toast.success('AI setup with this key copied');
    } catch {
      toast.error("Couldn't copy: use Copy AI setup above and paste the key in by hand");
    }
  }

  async function revoke(k: ApiKey) {
    if (!confirm(`Revoke "${k.name}"? Anything using it stops working at once. This can't be undone.`)) return;
    try {
      await api.delete(`/api/v1/api-keys/${k.id}`);
      toast.success(`"${k.name}" revoked`);
      await load();
    } catch {
      // the API client already showed the error
    }
  }

  onMount(load);
</script>

<div class="bg-zinc-950 border border-zinc-800 rounded-2xl p-6 shadow-sm space-y-4">
  <div class="flex items-center justify-between gap-4">
    <div>
      <h2 class="text-base font-medium text-white flex items-center gap-2"><KeySquare class="w-4 h-4 text-zinc-400" /> API keys</h2>
      <p class="text-xs text-zinc-500 mt-0.5">
        For tools such as the WhatsApp bot. A key acts as the admin who created it and can use the same lead filters as this dashboard.
        It can never delete anything, manage admins or keys, or change system settings. What it changes is recorded in the <a href="/audit" class="underline hover:text-white">audit log</a>.
      </p>
    </div>
    {#if !creating}
      <button onclick={() => { creating = true; created = null; }} class="shrink-0 px-3 py-1.5 rounded-xl bg-white text-black text-xs font-semibold flex items-center gap-1.5 cursor-pointer">
        <Plus class="w-3.5 h-3.5" /> New key
      </button>
    {/if}
  </div>

  {#if creating}
    <form onsubmit={(e) => { e.preventDefault(); create(); }} class="grid sm:grid-cols-4 gap-2 text-xs">
      <input bind:value={name} required maxlength="100" placeholder="Name, e.g. WA bot – Ayu" class="sm:col-span-2 px-3 py-2 bg-black border border-zinc-800 rounded-xl text-white placeholder-zinc-600" />
      <select bind:value={access} class="px-3 py-2 bg-black border border-zinc-800 rounded-xl text-white" aria-label="Access">
        <option value="read_write">Read & write</option>
        <option value="read">Read-only</option>
      </select>
      <select bind:value={expiresInDays} class="px-3 py-2 bg-black border border-zinc-800 rounded-xl text-white" aria-label="Expires">
        {#each EXPIRY_OPTIONS as o (o.days)}
          <option value={o.days}>{o.days ? `Expires in ${o.label}` : 'Never expires'}</option>
        {/each}
      </select>
      <div class="sm:col-span-4 flex gap-2 justify-end">
        <button type="button" onclick={() => (creating = false)} class="px-3 py-2 rounded-xl bg-zinc-900 text-zinc-400 cursor-pointer">Cancel</button>
        <button type="submit" disabled={busy || !name.trim()} class="px-3 py-2 rounded-xl bg-white text-black font-semibold disabled:opacity-50 cursor-pointer">{busy ? 'Creating…' : 'Create key'}</button>
      </div>
    </form>
  {/if}

  {#if created}
    <div class="p-4 rounded-xl border border-emerald-900/60 bg-emerald-950/20 space-y-3 text-xs">
      <div class="text-emerald-300 font-medium">Copy "{created.name}" now. It won't be shown again.</div>
      <div class="flex gap-2">
        <input readonly value={created.key} onfocus={(e) => e.currentTarget.select()} class="flex-1 px-3 py-2 bg-black border border-zinc-800 rounded-xl text-white font-mono" />
        <button onclick={copyKey} class="px-3 py-2 rounded-xl bg-white text-black font-semibold flex items-center gap-1.5 cursor-pointer">
          {#if copied}<Check class="w-3.5 h-3.5" /> Copied{:else}<Copy class="w-3.5 h-3.5" /> Copy{/if}
        </button>
      </div>
      {#if setupFor}
        <button onclick={copySetup} class="px-3 py-2 rounded-xl border border-emerald-800 text-emerald-200 hover:text-white font-semibold flex items-center gap-1.5 cursor-pointer">
          <FileText class="w-3.5 h-3.5" /> Copy AI setup with this key
        </button>
        <div class="text-zinc-500">Pastes as one document with the key filled in: give it to the AI. Anyone who reads it can use the key, so give it only to the AI.</div>
      {/if}
      <div class="text-zinc-400">Or use it as a bearer token, e.g. look up the lead behind a WhatsApp number:</div>
      <pre class="px-3 py-2 bg-black border border-zinc-800 rounded-xl text-zinc-300 overflow-x-auto">curl -H "Authorization: Bearer {created.prefix}…" \
  "{apiBase}/businesses?phone=6281234567890"</pre>
      <button onclick={() => (created = null)} class="px-3 py-1.5 rounded-lg bg-zinc-900 text-zinc-300 cursor-pointer">I've saved it</button>
    </div>
  {/if}

  <div class="divide-y divide-zinc-900 text-xs">
    {#each keys as k (k.id)}
      {@const st = keyStatus(k)}
      <div class="py-2.5 flex flex-wrap items-center gap-3 {st === 'active' ? '' : 'opacity-50'}">
        <div class="flex-1 min-w-[220px]">
          <div class="text-white font-medium flex items-center gap-1.5 flex-wrap">
            {k.name}
            <span class="font-mono text-[10px] text-zinc-500">{k.prefix}…</span>
            <span class="text-[10px] px-1.5 py-0.5 rounded-full border {k.access === 'read' ? 'border-zinc-800 text-zinc-400' : 'border-sky-900 text-sky-300'}">{k.access === 'read' ? 'read-only' : 'read & write'}</span>
            {#if st !== 'active'}<span class="text-[10px] px-1.5 py-0.5 rounded-full bg-zinc-900 text-zinc-500 border border-zinc-800">{st}</span>{/if}
          </div>
          <div class="text-zinc-500">
            by {k.admin_name} · created {day(k.created_at)} · expires {day(k.expires_at)} · last used {fmt(k.last_used_at)}{k.last_used_ip ? ` from ${k.last_used_ip}` : ''}
          </div>
        </div>
        {#if st === 'active'}
          <button onclick={() => revoke(k)} class="px-2.5 py-1.5 rounded-lg border border-zinc-800 text-zinc-400 hover:text-red-300 flex items-center gap-1 cursor-pointer">
            <Ban class="w-3.5 h-3.5" /> Revoke
          </button>
        {/if}
      </div>
    {:else}
      <div class="py-3 text-zinc-500">No keys yet.</div>
    {/each}
  </div>
</div>

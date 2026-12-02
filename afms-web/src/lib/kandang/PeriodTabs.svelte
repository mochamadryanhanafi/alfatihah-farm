<script lang="ts">
	import { page } from '$app/state';
	import { PERIOD_TABS, periodHref, type KPeriod } from './helpers';

	let {
		active,
		from = '',
		to = '',
		/** Param query yang dipertahankan saat tab diganti dikelola lewat `periodHref` (kursor dibuang). */
		fromParam = 'from',
		toParam = 'to',
		periodParam = 'period',
		cursorParams = ['cursor'],
		tabs = PERIOD_TABS
	}: {
		active: KPeriod;
		from?: string;
		to?: string;
		fromParam?: string;
		toParam?: string;
		periodParam?: string;
		cursorParams?: string[];
		tabs?: { key: KPeriod; label: string }[];
	} = $props();

	// svelte-ignore state_referenced_locally
	let f = $state(from);
	// svelte-ignore state_referenced_locally
	let t = $state(to);

	const hidden = $derived(
		[...page.url.searchParams.entries()].filter(([k]) => ![periodParam, fromParam, toParam, ...cursorParams].includes(k))
	);
	const href = (key: KPeriod) => {
		const u = new URL(page.url.href);
		for (const c of cursorParams) u.searchParams.delete(c);
		return periodHref(u, key, f, t);
	};
</script>

<div class="periods" role="group" aria-label="Periode">
	{#each tabs as p (p.key)}
		<a href={href(p.key)} class:on={active === p.key} aria-current={active === p.key ? 'true' : undefined}>{p.label}</a>
	{/each}
</div>
{#if active === 'custom'}
	<form class="custom" method="GET">
		{#each hidden as [k, v] (k + v)}<input type="hidden" name={k} value={v} />{/each}
		<input type="hidden" name={periodParam} value="custom" />
		<label>Tanggal Mulai <input type="date" name={fromParam} bind:value={f} required /></label>
		<label>Tanggal Akhir <input type="date" name={toParam} bind:value={t} required /></label>
		<button type="submit" class="apply">Terapkan</button>
	</form>
{/if}

<style>
	.periods {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		padding: 4px;
		margin-bottom: 12px;
		width: fit-content;
		max-width: 100%;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.periods a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.periods a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.custom {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 12px;
		margin-bottom: 12px;
	}
	.custom label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
	}
	.custom input[type='date'] {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.apply {
		min-height: var(--size-control);
		padding: 0 16px;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
</style>

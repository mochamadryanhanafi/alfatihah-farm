<script lang="ts">
	import { page } from '$app/state';
	import { PERIOD_LABEL, type PeriodKey } from './period';

	let {
		periods,
		current,
		range,
		today,
		customInvalid = false
	}: {
		periods: readonly PeriodKey[];
		current: PeriodKey;
		range: { from: string; to: string } | null;
		today: string;
		customInvalid?: boolean;
	} = $props();

	/** Tautan chip: pertahankan saringan lain (kecuali kursor), ganti periode. */
	function hrefFor(key: PeriodKey): string {
		const u = new URLSearchParams(page.url.searchParams.toString());
		u.delete('cursor');
		u.set('period', key);
		if (key === 'custom') {
			const r = range ?? { from: today.slice(0, 8) + '01', to: today };
			u.set('from', r.from);
			u.set('to', r.to);
		} else {
			u.delete('from');
			u.delete('to');
		}
		return `${page.url.pathname}?${u}`;
	}

	/** Isian tanggal Custom: GET biasa (jalan tanpa JS), membawa saringan lain sebagai field tersembunyi. */
	const carry = $derived(
		[...page.url.searchParams.entries()].filter(([k]) => !['cursor', 'period', 'from', 'to'].includes(k))
	);
</script>

{#if customInvalid}
	<p class="banner danger" role="alert">
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md (mengikuti Dashboard) -->
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan Bulan Ini.</span>
	</p>
{/if}

<div class="periods" role="group" aria-label="Periode">
	{#each periods as key (key)}
		<a href={hrefFor(key)} class:on={current === key} aria-current={current === key ? 'true' : undefined}>{PERIOD_LABEL[key]}</a>
	{/each}
</div>

{#if current === 'custom'}
	<form class="custom" method="GET" action={page.url.pathname}>
		<input type="hidden" name="period" value="custom" />
		{#each carry as [k, v] (k + v)}<input type="hidden" name={k} value={v} />{/each}
		<label>Tanggal Mulai <input type="date" name="from" value={range?.from ?? ''} required /></label>
		<label>Tanggal Akhir <input type="date" name="to" value={range?.to ?? ''} required /></label>
		<button type="submit" class="apply">Terapkan</button>
	</form>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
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
		min-height: 36px;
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

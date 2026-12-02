<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		q,
		placeholder = 'Cari…',
		activeCount = 0,
		resetHref,
		hiddenFields = {},
		children
	}: {
		/** undefined = tanpa kotak cari (endpoint tanpa parameter `q`). */
		q?: string;
		placeholder?: string;
		activeCount?: number;
		resetHref: string;
		hiddenFields?: Record<string, string>;
		children?: Snippet;
	} = $props();

	let open = $state(false);
</script>

<!-- GET biasa: berfungsi tanpa JS; kursor hilang karena tidak ikut dikirim. Pola FilterBar, kotak cari opsional. -->
<form class="fb" method="GET" role="search">
	{#each Object.entries(hiddenFields) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
	{#if q !== undefined}<input class="q" type="search" name="q" value={q} {placeholder} aria-label="Cari" />{/if}
	{#if children}
		<button type="button" class="toggle" aria-expanded={open} onclick={() => (open = !open)}>
			Filter{#if activeCount > 0}<span class="badge">{activeCount}</span>{/if}
		</button>
		<div class="adv" class:open>{@render children()}</div>
	{/if}
	<div class="act">
		<button type="submit" class="go">Tampilkan</button>
		<a href={resetHref} class="reset">Reset</a>
	</div>
</form>

<style>
	.fb {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
		margin-bottom: 4px;
	}
	.q {
		flex: 1 1 240px;
		min-height: var(--size-control);
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.toggle {
		display: none;
		min-height: var(--size-control);
		padding: 0 14px;
		border: var(--border-width) dashed var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.badge {
		margin-left: 6px;
		padding: 0 6px;
		border-radius: 9px;
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 700 12px/18px var(--font-sans);
	}
	.adv {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
	}
	.adv :global(label) {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.adv :global(select),
	.adv :global(input) {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.act {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.go {
		min-height: var(--size-control);
		padding: 0 16px;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.reset {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		font: 500 14px/20px var(--font-sans);
	}
	@media (max-width: 720px) {
		.toggle {
			display: inline-block;
		}
		.adv {
			display: none;
			width: 100%;
		}
		.adv.open {
			display: grid;
		}
	}
</style>

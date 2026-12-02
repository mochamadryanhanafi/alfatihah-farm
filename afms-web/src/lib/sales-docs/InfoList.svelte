<script module lang="ts">
	export interface InfoRow {
		label: string;
		value?: string | null;
		/** Bila ada → nilai menjadi tautan. */
		href?: string | null;
	}
</script>

<script lang="ts">
	let { rows }: { rows: InfoRow[] } = $props();
</script>

<dl>
	{#each rows as r (r.label)}
		<div>
			<dt>{r.label}</dt>
			<dd>{#if r.href}<a href={r.href}>{r.value}</a>{:else}{r.value ?? '—'}{/if}</dd>
		</div>
	{/each}
</dl>

<style>
	dl {
		display: grid;
		gap: 12px;
		margin: 0;
	}
	div {
		display: grid;
		gap: 2px;
	}
	dt {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		overflow-wrap: anywhere;
	}
</style>

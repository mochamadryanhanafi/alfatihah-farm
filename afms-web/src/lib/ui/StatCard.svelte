<script lang="ts">
	let {
		label,
		value,
		sub,
		href,
		tone = 'neutral'
	}: {
		label: string;
		value: string;
		/** Keterangan di bawah angka (mis. "Jantan 255 · Betina 166"). */
		sub?: string;
		/** Kartu stat adalah tautan ke daftar terfilter (DESIGN.md §1). */
		href?: string;
		tone?: 'neutral' | 'danger' | 'warning' | 'success';
	} = $props();
</script>

{#if href}
	<a class="stat {tone}" {href}>
		<span class="label">{label}</span>
		<span class="value">{value}</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
	</a>
{:else}
	<div class="stat {tone}">
		<span class="label">{label}</span>
		<span class="value">{value}</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
	</div>
{/if}

<style>
	.stat {
		display: grid;
		gap: 2px;
		align-content: start;
		padding: 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
	}
	a.stat:hover {
		border-color: var(--color-brand-600);
	}
	.label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.value {
		font: 700 26px/34px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.danger .value {
		color: var(--color-danger);
	}
	.warning .value {
		color: var(--color-warning);
	}
	.success .value {
		color: var(--color-success);
	}
	.sub {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

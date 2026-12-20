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
	/* Kartu ringkasan berwarna per nada + pita atas (DESIGN.md §1 "Penegasan"). Nada tetap disertai teks/angka. */
	.stat {
		--tone: var(--color-brand-600);
		--tone-line: var(--color-brand-line);
		position: relative;
		display: grid;
		gap: 2px;
		align-content: start;
		padding: 18px 16px 16px;
		background: var(--gradient-stat-neutral);
		border: var(--border-width) solid var(--tone-line);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
		overflow: hidden;
	}
	.stat::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 4px;
		background: var(--tone);
	}
	.neutral::before {
		background: var(--gradient-primary);
	}
	.danger {
		--tone: var(--color-danger);
		--tone-line: var(--color-danger-border);
		background: var(--gradient-stat-danger);
	}
	.warning {
		--tone: var(--color-warning);
		--tone-line: var(--color-warning-border);
		background: var(--gradient-stat-warning);
	}
	.success {
		--tone: var(--color-success);
		--tone-line: var(--color-success-border);
		background: var(--gradient-stat-success);
	}
	a.stat {
		transition: border-color 0.15s ease, transform 0.15s ease;
	}
	a.stat:hover {
		border-color: var(--tone);
		transform: translateY(-1px);
	}
	.label {
		font: 700 12px/18px var(--font-sans);
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--color-text-strong);
	}
	.value {
		font: 800 30px/38px var(--font-sans);
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
		overflow-wrap: anywhere;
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
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	@media (max-width: 720px) {
		.value {
			font-size: 26px;
			line-height: 34px;
		}
	}
</style>

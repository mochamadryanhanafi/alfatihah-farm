<script lang="ts">
	import { dateTime } from '#lib/format/index';

	// Stepper 4 langkah dari enum shipment_status: Belum Berangkat → Dalam Perjalanan → Diterima Customer → Selesai.
	let {
		status,
		departedAt,
		receivedAt
	}: { status: string; departedAt?: string | null; receivedAt?: string | null } = $props();

	const STEPS = [
		{ key: 'not_departed', label: 'Belum Berangkat' },
		{ key: 'in_transit', label: 'Dalam Perjalanan' },
		{ key: 'received', label: 'Diterima Customer' },
		{ key: 'completed', label: 'Selesai' }
	];
	const idx = $derived(STEPS.findIndex((s) => s.key === status));
	const time = (key: string) => (key === 'in_transit' ? departedAt : key === 'received' ? receivedAt : null);
</script>

<ol class="steps" aria-label="Status pengiriman">
	{#each STEPS as s, i (s.key)}
		{@const state = status === 'cancelled' ? 'todo' : i < idx ? 'done' : i === idx ? 'current' : 'todo'}
		<li class={state} aria-current={state === 'current' ? 'step' : undefined}>
			<span class="dot" aria-hidden="true">{state === 'done' ? '✓' : i + 1}</span>
			<span class="lab">{s.label}</span>
			{#if state !== 'todo' && time(s.key)}<span class="time">{dateTime(time(s.key)!)}</span>{/if}
		</li>
	{/each}
</ol>

<style>
	.steps {
		list-style: none;
		margin: 0 0 16px;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
	}
	@media (min-width: 720px) {
		.steps {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr);
		column-gap: 10px;
		align-items: center;
		padding: 12px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	.dot {
		grid-row: span 2;
		width: 28px;
		height: 28px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border-radius: 50%;
		border: var(--border-width) solid var(--color-border);
		background: var(--color-surface-muted);
		color: var(--color-text-secondary);
		font: 600 13px/16px var(--font-sans);
	}
	.lab {
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.time {
		grid-column: 2;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.done .dot {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.done .lab {
		color: var(--color-text);
	}
	.current {
		border-color: var(--color-brand-600);
	}
	.current .dot {
		background: var(--color-brand-600);
		border-color: var(--color-brand-600);
		color: var(--color-on-brand);
	}
	.current .lab {
		color: var(--color-text);
	}
</style>

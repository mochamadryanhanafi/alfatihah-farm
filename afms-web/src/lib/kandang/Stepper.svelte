<script lang="ts">
	let { steps, current }: { steps: readonly string[]; current: number } = $props();
	// current: indeks langkah aktif; langkah sebelumnya selesai. current >= steps.length → semua selesai.
</script>

<ol class="stepper" aria-label="Tahapan mutasi">
	{#each steps as s, i (s)}
		{@const done = i < current}
		{@const now = i === current}
		<li class:done class:now aria-current={now ? 'step' : undefined}>
			<span class="dot" aria-hidden="true">{#if done}✓{:else}{i + 1}{/if}</span>
			<span class="txt">{s}<span class="sr">{done ? ' (selesai)' : now ? ' (tahap sekarang)' : ' (belum)'}</span></span>
		</li>
	{/each}
</ol>

<style>
	.stepper {
		display: flex;
		flex-wrap: wrap;
		gap: 12px 24px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 32px;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.dot {
		display: inline-grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: 50%;
		border: var(--border-width) solid var(--color-input-border);
		font: 700 13px/1 var(--font-sans);
		background: var(--color-surface);
	}
	li.done {
		color: var(--color-success);
	}
	li.done .dot {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	li.now {
		color: var(--color-brand-700);
		font-weight: 700;
	}
	li.now .dot {
		background: var(--color-brand-100);
		border-color: var(--color-brand-600);
		color: var(--color-brand-700);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>

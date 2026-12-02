<script lang="ts">
	import { BATCH_STAGES } from './labels';

	let {
		stage,
		cancelled = false
	}: {
		/** 0..3 dari `batchStage(status)`; -1 bila dibatalkan. */
		stage: number;
		cancelled?: boolean;
	} = $props();
</script>

<ol class="stepper" aria-label="Tahap batch potong">
	{#each BATCH_STAGES as name, i (name)}
		<li class:done={!cancelled && i < stage} class:current={!cancelled && i === stage} aria-current={!cancelled && i === stage ? 'step' : undefined}>
			<span class="dot" aria-hidden="true">{!cancelled && i < stage ? '✓' : i + 1}</span>
			<span class="name">{name}{#if !cancelled && i < stage}<span class="sr"> (selesai)</span>{/if}</span>
		</li>
	{/each}
</ol>
{#if cancelled}<p class="cancel" role="status">Batch ini dibatalkan.</p>{/if}

<style>
	.stepper {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 10px;
		border-top: 3px solid var(--color-border);
		color: var(--color-text-secondary);
		font: 500 13px/18px var(--font-sans);
	}
	li.done {
		border-top-color: var(--color-success);
		color: var(--color-text-strong);
	}
	li.current {
		border-top-color: var(--color-brand-600);
		color: var(--color-brand-700);
		font-weight: 700;
	}
	.dot {
		flex: none;
		display: inline-grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border-radius: 999px;
		border: var(--border-width) solid currentColor;
		font: 700 12px/16px var(--font-sans);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
	}
	.cancel {
		margin: 8px 0 0;
		color: var(--color-danger);
		font: 500 13px/18px var(--font-sans);
	}
	@media (max-width: 720px) {
		.stepper {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>

<script lang="ts">
	import type { Snippet } from 'svelte';

	let { tone = 'neutral', children }: { tone?: 'neutral' | 'danger' | 'warning' | 'success' | 'info'; children: Snippet } = $props();
</script>

<span class="badge {tone}">{@render children()}</span>

<style>
	.badge {
		display: inline-flex;
		align-items: center;
		min-height: 22px;
		padding: 0 8px;
		border: var(--border-width) solid var(--color-border);
		border-radius: 999px;
		font: 600 12px/16px var(--font-sans);
		white-space: nowrap;
	}
	.neutral {
		background: var(--color-surface-muted);
		color: var(--color-text-strong);
	}
	.danger {
		background: var(--color-danger-bg);
		border-color: var(--color-danger-border);
		color: var(--color-danger);
	}
	.warning {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
		color: var(--color-warning);
	}
	.success {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.info {
		background: var(--color-info-bg);
		border-color: var(--color-info-border);
		color: var(--color-info);
	}
</style>

<script lang="ts">
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';

	let { title, message, href }: { title: string; message: string; href: string } = $props();
</script>

<Card pad={false}>
	<EmptyState icon="circle-alert" {title} description={message}>
		<a class="retry" {href}>Coba lagi</a>
	</EmptyState>
</Card>

<style>
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>

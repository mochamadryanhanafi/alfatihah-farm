<script lang="ts">
	import Badge from '#lib/ui/Badge.svelte';
	import { label, TASK_STATUS_LABEL, TASK_STATUS_TONE } from './labels';

	let { status }: { status: string } = $props();
	const tone = $derived((TASK_STATUS_TONE[status] ?? 'neutral') as 'neutral' | 'danger' | 'success' | 'info');
</script>

<Badge {tone}>{label(TASK_STATUS_LABEL, status)}</Badge>

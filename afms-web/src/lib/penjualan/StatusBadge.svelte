<script lang="ts">
	import Badge from '#lib/ui/Badge.svelte';
	import { entry, type Tone } from './labels';

	let { map, value }: { map: Record<string, { label: string; tone: Tone }>; value: string | null | undefined } = $props();
	const e = $derived(entry(map, value));
</script>

<Badge tone={e.tone}>{e.label}</Badge>

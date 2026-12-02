<script lang="ts">
	import Badge from '#lib/ui/Badge.svelte';
	import { scoreTone } from './helpers';
	import { SCORE_TEXT } from './labels';
	import type { Tone } from './types';

	let { score, tone }: { score: number; tone?: Tone } = $props();
	const t = $derived(scoreTone(score, tone));
</script>

<!-- Warna selalu disertai teks (bukan hanya warna). -->
<Badge tone={t}>{score} · {SCORE_TEXT[t] ?? ''}</Badge>

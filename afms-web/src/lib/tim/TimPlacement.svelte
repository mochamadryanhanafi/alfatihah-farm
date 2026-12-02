<script lang="ts">
	import { label, SHIFT_LABEL } from './labels';
	import type { TransferSide } from './types';

	let { side }: { side: TransferSide | null } = $props();
</script>

{#if side}{side.pen.name} · Blok {side.block.name} · {label(SHIFT_LABEL, side.shift)}{:else}—{/if}

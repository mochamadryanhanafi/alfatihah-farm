<script lang="ts">
	import { ICONS } from './icons';

	let {
		name,
		size = 20,
		label
	}: {
		name: string;
		size?: number;
		/** Teks aksesibel; kosong = dekoratif (disembunyikan dari pembaca layar). */
		label?: string;
	} = $props();

	const Cmp = $derived(ICONS[name]);
</script>

{#if Cmp}
	<Cmp {size} strokeWidth={1.8} aria-hidden={label ? undefined : 'true'} aria-label={label} role={label ? 'img' : undefined} />
{/if}

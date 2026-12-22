<script lang="ts">
	import type { Snippet } from 'svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';

	// Pembungkus FilterBar untuk daftar Kandang (di dalam Card → layout inset). Pola: Cari · Filter lanjutan (popup) · Reset.
	let {
		q = '',
		placeholder = 'Cari…',
		search = true,
		activeCount = 0,
		resetHref,
		hiddenFields = {},
		children
	}: {
		q?: string;
		placeholder?: string;
		/** Tampilkan kotak cari (Pemberian Pakan tidak punya, DESIGN §6.5). */
		search?: boolean;
		/** Jumlah saringan lanjutan aktif (lencana tombol Filter lanjutan). */
		activeCount?: number;
		resetHref: string;
		hiddenFields?: Record<string, string>;
		children?: Snippet;
	} = $props();
</script>

<FilterBar {q} {placeholder} {search} {activeCount} {resetHref} {hiddenFields} layout="inset" {children} />

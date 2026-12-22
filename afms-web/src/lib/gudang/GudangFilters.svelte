<script lang="ts">
	import type { Snippet } from 'svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';

	// Pembungkus FilterBar untuk daftar Gudang. Pola: Cari · Filter lanjutan (popup) · Reset.
	let {
		q,
		placeholder = 'Cari…',
		activeCount = 0,
		resetHref,
		hiddenFields = {},
		children
	}: {
		/** undefined = tanpa kotak cari (endpoint tanpa parameter `q`). */
		q?: string;
		placeholder?: string;
		activeCount?: number;
		resetHref: string;
		hiddenFields?: Record<string, string>;
		children?: Snippet;
	} = $props();
</script>

<FilterBar q={q ?? ''} search={q !== undefined} {placeholder} {activeCount} {resetHref} {hiddenFields} layout="tight" {children} />

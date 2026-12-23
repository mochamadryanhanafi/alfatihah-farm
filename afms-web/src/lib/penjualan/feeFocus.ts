import { onMount } from 'svelte';
import { SvelteSet } from 'svelte/reactivity';

/**
 * Isian biaya yang belum selesai diketik; peringatan biaya kecil ditahan selama itu (mengetik 150000 melewati 1, 15, 150).
 *
 * Bila isian ditinggalkan karena tombol tetikus/sentuhan ditekan, penahanan baru dilepas SETELAH kliknya selesai:
 * peringatan menambah tinggi form, dan tombol yang bergeser di antara tekan dan lepas membuat kliknya hilang.
 * Panggil saat inisialisasi komponen.
 */
export function createFeeFocus() {
	const held = new SvelteSet<string>();
	let focused: string | null = null;
	let pressed = false;

	const release = () => {
		for (const k of [...held]) if (k !== focused) held.delete(k);
	};

	onMount(() => {
		const down = (e: MouseEvent) => {
			if (e.button === 0) pressed = true;
		};
		// `click` dikirim tepat setelah `mouseup`, jadi pelepasan ditunda satu giliran.
		const up = () => {
			pressed = false;
			setTimeout(release);
		};
		window.addEventListener('mousedown', down, true);
		window.addEventListener('mouseup', up, true);
		window.addEventListener('dragend', up, true);
		return () => {
			window.removeEventListener('mousedown', down, true);
			window.removeEventListener('mouseup', up, true);
			window.removeEventListener('dragend', up, true);
		};
	});

	return {
		/** `true` selama peringatan untuk isian `k` harus ditahan. */
		holds: (k: string) => held.has(k),
		enter(k: string) {
			focused = k;
			held.add(k);
		},
		leave(k: string) {
			if (focused === k) focused = null;
			if (!pressed) held.delete(k);
		}
	};
}

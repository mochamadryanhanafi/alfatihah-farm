// Pembungkus `use:enhance`: kunci tombol selama proses, dan fokus ke galat pertama setelah gagal.
import { tick } from 'svelte';
import type { SubmitFunction } from '$app/forms';

export function submitWith(setBusy: (busy: boolean) => void, after?: (result: { type: string }) => void): SubmitFunction {
	return () => {
		setBusy(true);
		return async ({ result, update }) => {
			// Isian tidak direset (form dibangun ulang lewat {#key version} setelah data dimuat ulang).
			await update({ reset: false, invalidateAll: result.type === 'success' });
			setBusy(false);
			if (result.type === 'failure') {
				await tick();
				document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
			}
			after?.(result);
		};
	};
}

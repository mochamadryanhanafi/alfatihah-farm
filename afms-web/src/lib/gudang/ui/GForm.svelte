<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Formulir halaman penuh Gudang (Terima ke Cold Storage, Penerimaan Manual, Proses Produk).
	// Validasi dilakukan server saat simpan (semua galat sekaligus, juga tanpa JS); tombol terkunci selama
	// proses; Idempotency-Key baru bila isian berubah; fokus ke galat pertama.
	type Result = { message?: string; fields?: { field: string; message: string }[]; values?: Record<string, string> } | null | undefined;
	let {
		result,
		idem,
		submitLabel,
		cancelHref,
		children
	}: {
		result?: Result;
		idem: string;
		submitLabel: string;
		cancelHref: string;
		children: Snippet<[{ errors: Record<string, string>; v: Record<string, string> }]>;
	} = $props();

	const errors = $derived(Object.fromEntries((result?.fields ?? []).map((f) => [f.field, f.message])));
	const v = $derived(result?.values ?? {});
	// svelte-ignore state_referenced_locally
	let key = $state(idem);
	let busy = $state(false);
</script>

<form
	class="g-form"
	method="POST"
	novalidate
	oninput={() => (key = crypto.randomUUID())}
	use:enhance={() => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	}}
>
	<input type="hidden" name="idem" value={key} />
	{#if result?.message}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{result.message}</span></p>
	{/if}
	{@render children({ errors, v })}
	<div class="actions">
		<Button type="submit" {busy}>{submitLabel}</Button>
		<Button variant="secondary" href={cancelHref}>Batal</Button>
	</div>
</form>

<style>
	.banner {
		margin: 0;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

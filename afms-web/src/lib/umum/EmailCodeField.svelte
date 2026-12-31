<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import TextField from '#lib/ui/TextField.svelte';
	import type { CodeResult } from './emailCode';

	// Kolom kode email + tombol kirim. Tombolnya milik form lain (`formId`), supaya Enter di sini tetap menyimpan form utama.
	let { formId, email, result, error, busy = false, value = $bindable('') }: { formId: string; email: string; result?: CodeResult | null; error?: string; busy?: boolean; value?: string } = $props();

	let left = $state(0);
	$effect(() => {
		if (!result) {
			left = 0; // tanpa ini tombol tetap mati setelah induk mengosongkan hasil
			return;
		}
		const until = Date.now() + result.wait * 1000;
		const tick = () => (left = Math.max(0, Math.ceil((until - Date.now()) / 1000)));
		tick();
		const t = setInterval(tick, 1000);
		return () => clearInterval(t);
	});
</script>

<div class="code">
	<TextField label="Kode dari Email" name="email_code" bind:value autocomplete="one-time-code" inputmode="numeric" {error} />
	<Button variant="secondary" type="submit" form={formId} {busy} disabled={left > 0}>{left > 0 ? `Kirim Ulang (${left})` : result?.sent ? 'Kirim Ulang' : 'Kirim Kode'}</Button>
	<!-- TODO(design) -->
	{#if result?.sent}
		<p class="note" role="status">Kode dikirim ke {result.sent}. Berlaku 10 menit. Periksa juga folder spam.</p>
	{:else if result?.message}
		<p class="note bad" role="alert">{result.message}</p>
	{:else}
		<p class="note">Kode 6 angka dikirim ke {email}.</p>
	{/if}
</div>

<style>
	.code {
		display: grid;
		gap: 8px;
		justify-items: start;
	}
	.code > :global(.field) {
		width: 100%;
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
		overflow-wrap: anywhere;
	}
	.bad {
		color: var(--color-danger);
	}
</style>

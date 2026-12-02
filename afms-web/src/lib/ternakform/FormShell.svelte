<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Kerangka formulir tulis (pola costs/new): banner galat server, kunci tombol selama proses, `Idempotency-Key` per percobaan,
	// fokus ke galat pertama. Validasi dilakukan server saat simpan (semua galat sekaligus) sehingga juga bekerja tanpa JS.
	let {
		banner,
		extra = [],
		reload = false,
		idem,
		submitLabel = 'Simpan',
		cancelHref,
		multipart = false,
		onresult,
		children,
		footer
	}: {
		banner?: string;
		extra?: string[];
		/** Tawarkan "Muat ulang" (409 stale_version / state_conflict). */
		reload?: boolean;
		idem: string;
		submitLabel?: string;
		cancelHref: string;
		multipart?: boolean;
		onresult?: (data: unknown) => void;
		children: Snippet;
		footer?: Snippet;
	} = $props();

	// svelte-ignore state_referenced_locally
	let key = $state(idem);
	let busy = $state(false);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ result, update }) => {
			await update({ reset: false });
			// Penolakan pasti (4xx) → percobaan baru; galat jaringan/server (keep) → kunci sama agar kirim ulang aman (KONV §7).
			if (result.type === 'failure' && !(result.data as { keep?: boolean } | undefined)?.keep) key = crypto.randomUUID();
			if (result.type === 'failure') onresult?.(result.data);
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
</script>

<form method="POST" enctype={multipart ? 'multipart/form-data' : undefined} use:enhance={onSubmit} novalidate>
	<input type="hidden" name="idem" value={key} />

	{#if banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{banner}
				{#each extra as m (m)}<br />{m}{/each}
				{#if reload}<br /><a href={typeof location === 'undefined' ? '' : location.pathname}>Muat ulang</a>{/if}
			</span>
		</p>
	{/if}

	{@render children()}

	<div class="actions">
		<Button type="submit" {busy}>{submitLabel}</Button>
		<Button variant="secondary" href={cancelHref}>Batal</Button>
		{@render footer?.()}
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 880px;
	}
	.banner {
		margin: 0;
	}
	.banner a {
		font-weight: 600;
		color: inherit;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

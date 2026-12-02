<script lang="ts">
	import { dateTime } from '#lib/format/index';
	import type { LabelResult } from '#lib/gudang/types';
	import Button from '#lib/ui/Button.svelte';
	import GField from './GField.svelte';
	import GudangDialog from './GudangDialog.svelte';

	// Cetak Label (kontrak 07 §6.12): salinan 1–5, alasan cetak ulang (wajib bila ada item yang pernah dicetak —
	// server yang memutuskan). PDF diunduh lewat URL bertanda tangan dari server; URL tidak disimpan di mana pun
	// selain hasil permintaan ini, dan diminta ulang bila kedaluwarsa.
	let {
		name,
		kind,
		ids,
		triggerLabel,
		title,
		disabled = false,
		action = '?/print'
	}: {
		name: string;
		kind: 'carcass' | 'product_lot';
		ids: string[];
		triggerLabel: string;
		title: string;
		disabled?: boolean;
		action?: string;
	} = $props();

	let dlg: GudangDialog | undefined = $state();
	const count = $derived(ids.length);
</script>

<Button variant="secondary" onclick={() => dlg?.open()} {disabled}>{triggerLabel}</Button>

<GudangDialog bind:this={dlg} {name} {title} description="{count} item dipilih. Lembar A4, label 60 × 40 mm, 3 per baris." {action} confirmLabel="Cetak Label">
	{#snippet children({ errors })}
		<input type="hidden" name="kind" value={kind} />
		{#each ids as id (id)}<input type="hidden" name="ids" value={id} />{/each}
		{#if errors.ids}<p class="err" role="alert">{errors.ids}</p>{/if}
		<GField name="copies" label="Salinan" value="1" inputmode="numeric" hint="1–5 salinan per item." error={errors.copies} />
		<!-- TODO(design): teks bantuan alasan cetak ulang belum ada di DESIGN.md §8.2 -->
		<GField
			name="reason"
			type="textarea"
			label="Alasan cetak ulang"
			optional
			hint="Wajib diisi bila ada item yang sudah pernah dicetak (5–300 karakter)."
			error={errors.reason}
		/>
	{/snippet}
	{#snippet success({ data, close })}
		{@const r = data.label as LabelResult}
		<p class="banner ok" role="status">{r.label_count} label siap dicetak ({r.document.page_count} halaman).</p>
		<p class="doc">
			<a class="dl" href={r.document.url} target="_blank" rel="noopener noreferrer">Unduh PDF · {r.document.filename}</a>
		</p>
		<!-- TODO(design): teks masa berlaku tautan unduhan -->
		<p class="muted">Tautan berlaku sampai {dateTime(r.document.expires_at)}. Bila sudah kedaluwarsa, minta tautan baru.</p>
		<div class="foot">
			<Button variant="secondary" onclick={() => dlg?.open()}>Minta tautan baru</Button>
			<Button onclick={close}>Tutup</Button>
		</div>
	{/snippet}
</GudangDialog>

<style>
	.err {
		margin: 0;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
	.doc {
		margin: 0;
	}
	.dl {
		font-weight: 600;
		overflow-wrap: anywhere;
	}
	.muted {
		margin: 0;
		color: var(--color-text-secondary);
		font: 400 13px/18px var(--font-sans);
	}
	.foot {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
		flex-wrap: wrap;
	}
	.banner {
		margin: 0;
	}
</style>

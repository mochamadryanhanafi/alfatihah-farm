<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import Field from '#lib/kandang/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { BULK_CONDITIONS, BULK_EXIT_CATEGORIES, BULK_LABEL, BULK_MAX, MOVE_REASONS, RELEASE_PARTNER, type BulkAction, type BulkResult } from './bulk';
	import { CONDITION_LABEL, EXIT_CATEGORY_LABEL } from './labels';

	// Bar aksi massal Master Data Ternak (DESIGN.md §5.1 butir 4): "n ekor dipilih" · Pilih semua hasil filter · aksi · field tambahan · Jalankan.
	// Alur dua langkah: Pratinjau (dry_run) lalu Jalankan; Jalankan hanya muncul bila isian tidak berubah sejak pratinjau.
	type Opt = { id: string; label: string };
	let {
		selected = $bindable([]),
		actions,
		action: formAction,
		total,
		shown,
		pens,
		blocks,
		partners,
		today,
		result
	}: {
		selected: string[];
		/** Aksi yang boleh (izin tambahan sudah dipenuhi); aksi terlarang dihilangkan. */
		actions: BulkAction[];
		/** URL form action (`?{saringan}&/bulk`). */
		action: string;
		/** Jumlah total hasil saringan (`page.total`); undefined bila server tidak mengirim. */
		total: number | undefined;
		shown: number;
		pens: Opt[];
		blocks: { id: string; pen_id: string; label: string; remaining: number; quarantine: boolean }[];
		partners: Opt[];
		today: string;
		result?: {
			phase?: string;
			values?: Record<string, string>;
			errors?: Record<string, string>;
			banner?: string;
			extra?: string[];
			result?: BulkResult;
			summary?: string;
			pv?: string;
			ok?: string;
		} | null;
	} = $props();

	// svelte-ignore state_referenced_locally
	let act = $state<string>(result?.values?.action ?? actions[0] ?? '');
	// svelte-ignore state_referenced_locally
	let toPen = $state(result?.values?.to_pen_id ?? '');
	let allFiltered = $state(false);
	let busy = $state(false);
	let dirty = $state(true);
	let key = $state(crypto.randomUUID());
	const v = (k: string, d = '') => result?.values?.[k] ?? d;
	const e = (k: string) => result?.errors?.[k];
	const penBlocks = $derived(blocks.filter((b) => b.pen_id === toPen));
	const canAll = $derived(total !== undefined && total > shown);
	const count = $derived(allFiltered && total !== undefined ? total : selected.length);
	const preview = $derived(result?.phase === 'preview' && result.result && !dirty ? result : null);
	const failedRows = $derived((result?.result?.results ?? []).filter((r) => r.status !== 'ok').slice(0, 50));

	// Hasil baru → isian belum "kotor" lagi terhadap hasil itu.
	$effect(() => {
		if (result) dirty = false;
		if (result?.phase === 'commit' && result.ok) {
			selected = [];
			allFiltered = false;
		}
	});

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			key = crypto.randomUUID();
			await tick();
			document.querySelector<HTMLElement>('form.bulk [aria-invalid="true"]')?.focus();
		};
	};
</script>

{#if selected.length > 0 || allFiltered || result}
	<form class="bulk" method="POST" action={formAction} use:enhance={onSubmit} oninput={() => (dirty = true)} onchange={() => (dirty = true)} novalidate aria-label="Aksi massal ternak">
		{#each selected as id (id)}<input type="hidden" name="ids" value={id} />{/each}
		<input type="hidden" name="idem" value={key} />
		<input type="hidden" name="pv" value={result?.pv ?? ''} />
		<input type="hidden" name="expected_count" value={total ?? ''} />

		<div class="head">
			<strong role="status">{count.toLocaleString('id-ID')} ekor dipilih</strong>
			{#if canAll}
				<label class="chk">
					<input type="checkbox" name="all_filtered" value="1" bind:checked={allFiltered} disabled={total !== undefined && total > BULK_MAX} />
					Pilih semua hasil filter ({(total ?? 0).toLocaleString('id-ID')} ekor)
				</label>
				{#if total !== undefined && total > BULK_MAX}<span class="hint">Maksimal 500 ternak per aksi.</span>{/if}
			{/if}
			<button type="button" class="clear" onclick={() => { selected = []; allFiltered = false; dirty = true; }}>Hapus pilihan</button>
		</div>

		{#if result?.banner}
			<p class="banner danger" role="alert">
				<Icon name="circle-alert" size={20} />
				<span>{result.banner}{#each result.extra ?? [] as m (m)}<br />{m}{/each}</span>
			</p>
		{/if}
		{#if e('selection')}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {e('selection')}</p>{/if}
		{#if result?.ok}
			<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>{result.ok}</span></p>
		{/if}

		<div class="grid">
			<Field label="Aksi" error={e('action')}>
				{#snippet children(a)}
					<select id={a.id} name="action" bind:value={act} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						{#each actions as k (k)}<option value={k}>{BULK_LABEL[k]}</option>{/each}
					</select>
				{/snippet}
			</Field>

			{#if act === 'move_pen'}
				<Field label="Kandang tujuan" error={e('to_pen_id')}>
					{#snippet children(a)}
						<select id={a.id} name="to_pen_id" bind:value={toPen} aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih kandang</option>
							{#each pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
						</select>
					{/snippet}
				</Field>
				<Field label="Blok tujuan (opsional)" error={e('to_block_id')}>
					{#snippet children(a)}
						<select id={a.id} name="to_block_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Tanpa blok</option>
							{#each penBlocks as b (b.id)}<option value={b.id} selected={b.id === v('to_block_id')}>{b.label} · sisa {b.remaining}{b.quarantine ? ' · karantina' : ''}</option>{/each}
						</select>
					{/snippet}
				</Field>
				<Field label="Alasan mutasi" error={e('reason')}>
					{#snippet children(a)}
						<select id={a.id} name="reason" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							{#each MOVE_REASONS as r (r)}<option value={r} selected={r === v('reason', 'other')}>{{ separation: 'Pemisahan', capacity: 'Kapasitas', quarantine: 'Karantina', other: 'Lainnya' }[r]}</option>{/each}
						</select>
					{/snippet}
				</Field>
				<Field label="Tanggal mutasi (kosong = hari ini)" error={e('date')}>
					{#snippet children(a)}<input id={a.id} name="date" type="date" max={today} value={v('date')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
				<Field label="Catatan (opsional)" error={e('note')}>
					{#snippet children(a)}<input id={a.id} name="note" type="text" maxlength="255" value={v('note')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{:else if act === 'assign_partner'}
				<Field label="Mitra" error={e('partner_id')}>
					{#snippet children(a)}
						<select id={a.id} name="partner_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih mitra</option>
							<option value={RELEASE_PARTNER} selected={v('partner_id') === RELEASE_PARTNER}>Lepas mitra (tanpa mitra)</option>
							{#each partners as p (p.id)}<option value={p.id} selected={p.id === v('partner_id')}>{p.label}</option>{/each}
						</select>
					{/snippet}
				</Field>
			{:else if act === 'change_condition'}
				<Field label="Kondisi" error={e('condition')} hint="Kondisi Sakit dicatat lewat Kesehatan & Treatment.">
					{#snippet children(a)}
						<select id={a.id} name="condition" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih kondisi</option>
							{#each BULK_CONDITIONS as c (c)}<option value={c} selected={c === v('condition')}>{CONDITION_LABEL[c]}</option>{/each}
						</select>
					{/snippet}
				</Field>
			{:else if act === 'mark_exited'}
				<Field label="Jenis keluar" error={e('exit_category')} hint="Terjual, dipotong, dan mati dicatat dari modulnya masing-masing. Tidak dapat dikembalikan ke aktif.">
					{#snippet children(a)}
						<select id={a.id} name="exit_category" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih jenis keluar</option>
							{#each BULK_EXIT_CATEGORIES as c (c)}<option value={c} selected={c === v('exit_category')}>{EXIT_CATEGORY_LABEL[c] ?? c}</option>{/each}
						</select>
					{/snippet}
				</Field>
				<Field label="Tanggal keluar (kosong = hari ini)" error={e('exit_date')}>
					{#snippet children(a)}<input id={a.id} name="exit_date" type="date" max={today} value={v('exit_date')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
				<Field label="Tujuan (opsional)" error={e('destination')}>
					{#snippet children(a)}<input id={a.id} name="destination" type="text" maxlength="120" value={v('destination')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
				<Field label="Catatan (opsional)" error={e('exit_note')}>
					{#snippet children(a)}<input id={a.id} name="exit_note" type="text" maxlength="500" value={v('exit_note')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{/if}
		</div>

		{#if result?.result}
			<div class="res" role="status">
				<p class="sum"><strong>{result.phase === 'preview' ? 'Pratinjau' : 'Hasil'}:</strong> {result.summary}</p>
				{#if result.result.documents?.length}<p class="docs">Dokumen: {result.result.documents.map((d) => d.number).join(', ')}</p>{/if}
				{#if failedRows.length}
					<ul class="fails">
						{#each failedRows as r (r.livestock_id)}<li><strong>{r.eartag}</strong> — {r.error?.message ?? 'Gagal.'}</li>{/each}
					</ul>
				{/if}
			</div>
		{/if}

		<div class="btns">
			<Button type="submit" variant="secondary" {busy}>Pratinjau</Button>
			{#if preview && preview.result && preview.result.succeeded > 0}
				<!-- Jalankan: formaction memilih fase komit; pv memastikan isian sama dengan pratinjau. -->
				<button class="btn-run" type="submit" name="phase" value="commit" disabled={busy} aria-busy={busy}>Jalankan ({preview.result.succeeded} ekor)</button>
			{/if}
		</div>
	</form>
{/if}

<style>
	.bulk {
		display: grid;
		gap: 12px;
		padding: 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		position: sticky;
		top: 0;
		z-index: 2;
	}
	.head {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px 16px;
	}
	.chk {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		font: 500 14px/20px var(--font-sans);
	}
	.hint {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.clear {
		min-height: 44px;
		padding: 0 8px;
		border: 0;
		background: transparent;
		color: var(--color-brand-700);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.grid {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.banner {
		margin: 0;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.res {
		padding: 12px;
		background: var(--color-bg);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
	}
	.res p {
		margin: 0;
	}
	.fails {
		margin: 8px 0 0;
		padding-left: 18px;
		max-height: 200px;
		overflow: auto;
	}
	.btns {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.btn-run {
		min-height: var(--size-control);
		padding: 0 16px;
		border: var(--border-width) solid transparent;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.btn-run:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>

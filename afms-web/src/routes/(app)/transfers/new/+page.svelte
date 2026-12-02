<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { tick } from 'svelte';
	import '#lib/kandang/kandang.css';
	import { matchEartags, type TransferValues } from '#lib/kandang/createforms';
	import type { FormErrors } from '#lib/kandang/formkit';
	import { HEALTH_LABEL, QUARANTINE_REASON_LABEL, SEX_LABEL, TRANSFER_REASON_LABEL, TRANSFER_TYPE_LABEL, label } from '#lib/kandang/labels';
	import type { Lookup, TransferCandidate } from '#lib/kandang/types';
	import BlockSelect from '#lib/kandang/ui/BlockSelect.svelte';
	import Field from '#lib/kandang/ui/Field.svelte';
	import { weight } from '#lib/format/index';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	// Formulir Buat Mutasi (AFMS-205 / DESIGN §6.2): Jenis, Asal & Tujuan → Pilih Ternak → Tempel Eartag. Langsung tercatat saat disimpan.
	// Kapasitas blok, karantina, ternak terkunci Sales Order, dan nomor dokumen ditentukan server; pesannya ditampilkan apa adanya.
	// svelte-ignore state_referenced_locally
	const init = (form?.values ?? data.values) as TransferValues;
	// svelte-ignore state_referenced_locally
	let type = $state(init.type || 'pen');
	// svelte-ignore state_referenced_locally
	let sourcePen = $state(init.source_pen_id);
	// svelte-ignore state_referenced_locally
	let sourceBlock = $state(init.source_block_id);
	// svelte-ignore state_referenced_locally
	let destPenSel = $state(init.dest_pen_id);
	// svelte-ignore state_referenced_locally
	let destBlock = $state(init.dest_block_id);
	// svelte-ignore state_referenced_locally
	let reason = $state(init.reason);
	// svelte-ignore state_referenced_locally
	let qReason = $state(init.quarantine_reason);
	// svelte-ignore state_referenced_locally
	let selected = $state<string[]>([...init.livestock_ids]);
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);

	const errors: FormErrors = $derived((form?.errors ?? {}) as FormErrors);
	const v: TransferValues = $derived((form?.values ?? data.values) as TransferValues);
	// Mutasi Blok: kandang tujuan = kandang asal.
	const destPen = $derived(type === 'block' ? sourcePen : destPenSel);
	const penName = (id: string) => data.pens.find((p: Lookup) => p.id === id)?.label ?? '';

	// ---- Kandidat ternak (GET /v1/transfers/candidates) -----------------------------------------------
	let cands = $state<TransferCandidate[]>([]);
	let candLoading = $state(false);
	let candError = $state<string | null>(null);
	let candLoaded = $state(false);
	let sourcePop = $state<number | null>(null);
	let quarCount = $state<number | null>(null);
	let scope = $state<'quarantined' | 'all'>('quarantined'); // hanya Mutasi Hewan (server)
	let onlyQuar = $state(false); // saringan lokal untuk Mutasi Kandang/Blok
	let search = $state('');
	let seq = 0;

	const ready = $derived(type === 'animal' || (type === 'pen' && !!sourcePen) || (type === 'block' && !!sourcePen && !!sourceBlock));

	$effect(() => {
		const t = type;
		const sp = sourcePen;
		const sb = sourceBlock;
		const sc = scope;
		const ok = t === 'animal' || (t === 'pen' && !!sp) || (t === 'block' && !!sp && !!sb);
		const my = ++seq;
		if (!ok) {
			cands = [];
			candLoaded = false;
			candError = null;
			sourcePop = null;
			quarCount = null;
			candLoading = false;
			return;
		}
		candLoading = true;
		candError = null;
		(async () => {
			const rows: TransferCandidate[] = [];
			let cursor = '';
			let pop: number | null = null;
			let qc: number | null = null;
			// Muat sampai habis supaya "Pilih semua" dan tempel eartag berlaku untuk seluruh kandidat (kontrak 03 §5.2.2).
			for (let page = 0; page < 30; page++) {
				const q = new URLSearchParams({ kind: 'candidates', type: t });
				if (t !== 'animal') q.set('source_pen_id', sp);
				if (t === 'block') q.set('source_block_id', sb);
				if (t === 'animal') q.set('scope', sc);
				if (cursor) q.set('cursor', cursor);
				const res = await fetch(`/barns/options?${q}`);
				const j = (await res.json().catch(() => null)) as { ok: boolean; data?: TransferCandidate[]; page?: { has_more?: boolean; next_cursor?: string | null }; summary?: { source_population?: number; quarantined_count?: number } | null; message?: string } | null;
				if (my !== seq) return;
				if (!res.ok || !j?.ok) throw new Error(j?.message ?? 'Daftar ternak tidak dapat dimuat.');
				rows.push(...(j.data ?? []));
				pop = j.summary?.source_population ?? pop;
				qc = j.summary?.quarantined_count ?? qc;
				if (!j.page?.has_more || !j.page.next_cursor) break;
				cursor = j.page.next_cursor;
			}
			cands = rows;
			sourcePop = pop;
			quarCount = qc;
			candLoaded = true;
			const have = new Set(rows.map((r) => r.livestock_id));
			selected = selected.filter((id) => have.has(id));
		})()
			.catch((e: unknown) => {
				if (my !== seq) return;
				cands = [];
				candLoaded = false;
				candError = e instanceof Error ? e.message : 'Daftar ternak tidak dapat dimuat.';
			})
			.finally(() => {
				if (my === seq) candLoading = false;
			});
	});

	const shown = $derived(
		cands.filter((c) => {
			if (type !== 'animal' && onlyQuar && !c.is_quarantined) return false;
			const q = search.trim().toUpperCase();
			return q === '' || c.eartag.toUpperCase().includes(q);
		})
	);
	const allShownSelected = $derived(shown.length > 0 && shown.every((c) => selected.includes(c.livestock_id)));
	function toggleAll() {
		if (allShownSelected) selected = selected.filter((id) => !shown.some((c) => c.livestock_id === id));
		else selected = [...new Set([...selected, ...shown.map((c) => c.livestock_id)])];
	}
	function toggle(id: string) {
		selected = selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id];
	}

	// ---- Tempel eartag ----------------------------------------------------------------------------------
	let pasted = $state('');
	let pasteMsg = $state<string | null>(null);
	function applyPaste() {
		const { ids, missing } = matchEartags(pasted, cands);
		selected = [...new Set([...selected, ...ids])];
		// TODO(design): teks hasil tempel eartag belum ada di DESIGN.md
		pasteMsg = `${ids.length} eartag dipilih.${missing.length ? ` Tidak ada di daftar ternak: ${missing.join(', ')}.${type === 'animal' && scope === 'quarantined' ? ' Pilih "Semua ternak" bila ternak tidak sedang dikarantina.' : ''}` : ''}`;
	}

	// ---- Blok tujuan: sisa kapasitas ------------------------------------------------------------------
	let destBlocks = $state<Lookup[]>([]);
	const destMeta = $derived((destBlocks.find((b) => b.id === destBlock)?.meta ?? null) as { remaining?: number; is_quarantine?: boolean; code?: string } | null);
	const overCapacity = $derived(destMeta?.remaining !== undefined && selected.length > destMeta.remaining);

	function resetType() {
		sourceBlock = '';
		destBlock = '';
		selected = [];
		search = '';
		pasteMsg = null;
	}

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			(document.querySelector<HTMLElement>('form [aria-invalid="true"]') ?? document.getElementById('lv-err'))?.focus();
		};
	};
	const types = Object.entries(TRANSFER_TYPE_LABEL);
	const reasons = Object.entries(TRANSFER_REASON_LABEL);
</script>

<a class="k-back" href="/transfers">← Kembali</a>
<PageHeader title="Buat Mutasi" subtitle="Pindah ternak antar kandang atau antar blok — langsung tercatat saat disimpan." />

<form method="POST" use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={key} />
	{#each selected as id (id)}<input type="hidden" name="livestock_ids" value={id} />{/each}
	{#if type === 'block'}<input type="hidden" name="dest_pen_id" value={destPen} />{/if}

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{form.banner}{#each form.extra ?? [] as m (m)}<br />{m}{/each}
				{#if form.reload}<br /><button type="button" class="link-btn" onclick={() => invalidateAll()}>Muat ulang daftar ternak</button>{/if}
			</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">1 · Jenis, Asal &amp; Tujuan</h2>
		<div class="grid">
			<fieldset class="seg-f">
				<legend>Jenis Mutasi</legend>
				<div class="seg">
					{#each types as [k, text] (k)}
						<label class:on={type === k}><input type="radio" name="type" value={k} bind:group={type} onchange={resetType} />{text}</label>
					{/each}
				</div>
				{#if errors.type}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.type}</p>{/if}
			</fieldset>
			<Field label="Tanggal Mutasi" error={errors.date}>
				{#snippet children(a)}<input id={a.id} name="date" type="date" max={data.today} value={v.date} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>

			{#if type !== 'animal'}
				<Field label="Kandang Asal" error={errors.source_pen_id}>
					{#snippet children(a)}
						<select id={a.id} name="source_pen_id" bind:value={sourcePen} onchange={() => { sourceBlock = ''; selected = []; }} aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih kandang asal</option>
							{#each data.pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
						</select>
					{/snippet}
				</Field>
				{#if type === 'block'}
					<BlockSelect penId={sourcePen} bind:value={sourceBlock} name="source_block_id" label="Blok Asal" error={errors.source_block_id} />
				{/if}
			{/if}

			{#if type === 'block'}
				<Field label="Kandang Tujuan" hint="Mutasi Blok berlangsung di kandang yang sama.">
					{#snippet children(a)}<input id={a.id} type="text" value={penName(destPen)} readonly aria-describedby={a.describedby} />{/snippet}
				</Field>
			{:else}
				<Field label="Kandang Tujuan" error={errors.dest_pen_id}>
					{#snippet children(a)}
						<select id={a.id} name="dest_pen_id" bind:value={destPenSel} onchange={() => (destBlock = '')} aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih kandang tujuan</option>
							{#each data.pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
						</select>
					{/snippet}
				</Field>
			{/if}
			<BlockSelect
				penId={destPen}
				bind:value={destBlock}
				name="dest_block_id"
				label="Blok Tujuan"
				occupancy
				excludeId={type === 'block' ? sourceBlock : ''}
				error={errors.dest_block_id ?? (errors.dest_pen_id && type === 'block' ? errors.dest_pen_id : undefined)}
				hint={destMeta?.remaining !== undefined ? `Sisa kapasitas ${destMeta.remaining} ekor.` : undefined}
				onloaded={(b) => (destBlocks = b)}
			/>
		</div>
		{#if destMeta?.is_quarantine && reason !== 'quarantine'}
			<p class="note warn"><Icon name="circle-alert" size={16} /> Blok {destMeta.code ?? ''} adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina.</p>
		{/if}
	</Card>

	<Card>
		<h2 class="sec">Alasan</h2>
		<div class="grid">
			<Field label="Alasan Mutasi" error={errors.reason}>
				{#snippet children(a)}
					<select id={a.id} name="reason" bind:value={reason} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih alasan</option>
						{#each reasons as [k, text] (k)}<option value={k}>{text}</option>{/each}
					</select>
				{/snippet}
			</Field>
			{#if reason === 'quarantine'}
				<Field label="Alasan Karantina" error={errors.quarantine_reason}>
					{#snippet children(a)}
						<select id={a.id} name="quarantine_reason" bind:value={qReason} aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih alasan karantina</option>
							{#each Object.entries(QUARANTINE_REASON_LABEL) as [k, text] (k)}<option value={k}>{text}</option>{/each}
						</select>
					{/snippet}
				</Field>
			{/if}
			{#if reason === 'other'}
				<Field label="Keterangan Alasan (maksimal 120 karakter)" error={errors.reason_note}>
					{#snippet children(a)}<input id={a.id} name="reason_note" type="text" maxlength="120" autocomplete="off" value={v.reason_note} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{/if}
			<div class="wide">
				<Field label="Catatan (opsional, maksimal 500 karakter)" error={errors.notes}>
					{#snippet children(a)}<textarea id={a.id} name="notes" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes}</textarea>{/snippet}
				</Field>
			</div>
		</div>
	</Card>

	<Card pad={false}>
		<div class="k-pad k-card-head">
			<h2>2 · Pilih Ternak</h2>
			{#if ready}<span class="k-muted">{selected.length} dipilih{sourcePop !== null ? ` · isi asal ${sourcePop} ekor` : ''}</span>{/if}
		</div>
		<div class="pad">
			{#if errors.livestock_ids}<p class="err" role="alert" id="lv-err" tabindex="-1"><Icon name="circle-alert" size={16} /> {errors.livestock_ids}</p>{/if}
			{#if !ready}
				<!-- TODO(design): teks petunjuk sebelum asal dipilih belum ada di DESIGN.md -->
				<p class="note">Pilih {type === 'block' ? 'kandang dan blok asal' : 'kandang asal'} untuk menampilkan daftar ternak.</p>
			{:else}
				<div class="tools">
					<input type="search" aria-label="Cari eartag" placeholder="Cari eartag…" bind:value={search} />
					{#if type === 'animal'}
						<div class="chips" role="group" aria-label="Saringan ternak">
							<button type="button" class:on={scope === 'quarantined'} aria-pressed={scope === 'quarantined'} onclick={() => (scope = 'quarantined')}>Dikarantina{quarCount !== null ? ` (${quarCount})` : ''}</button>
							<button type="button" class:on={scope === 'all'} aria-pressed={scope === 'all'} onclick={() => (scope = 'all')}>Semua ternak</button>
						</div>
					{:else}
						<label class="chk"><input type="checkbox" bind:checked={onlyQuar} /> Hanya yang dikarantina{quarCount !== null ? ` (${quarCount})` : ''}</label>
					{/if}
					<Button variant="secondary" onclick={toggleAll} disabled={shown.length === 0}>{allShownSelected ? 'Batal pilih semua yang tampil' : 'Pilih semua yang tampil'}</Button>
				</div>

				{#if candLoading}
					<p class="note" role="status">Memuat daftar ternak…</p>
				{:else if candError}
					<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{candError}</span></p>
				{:else if candLoaded && cands.length === 0}
					<!-- TODO(design): teks kosong kandidat mutasi belum ada di DESIGN.md -->
					<p class="note">{type === 'animal' && scope === 'quarantined' ? 'Tidak ada ternak yang sedang dikarantina. Pilih "Semua ternak" untuk melihat seluruh ternak aktif.' : 'Tidak ada ternak aktif yang bisa dimutasi dari asal ini.'}</p>
				{:else if shown.length === 0}
					<p class="note">Tidak ada ternak yang cocok dengan pencarian atau saringan.</p>
				{:else}
					<div class="tbl-wrap">
						<table>
							<thead><tr><th scope="col"><span class="sr">Pilih</span></th><th scope="col">Eartag</th><th scope="col">Kandang / Blok</th><th scope="col">Kelamin</th><th scope="col" class="r">Bobot</th><th scope="col">Kondisi</th></tr></thead>
							<tbody>
								{#each shown as c (c.livestock_id)}
									<tr class:sel={selected.includes(c.livestock_id)}>
										<td><input type="checkbox" aria-label="Pilih {c.eartag}" checked={selected.includes(c.livestock_id)} onchange={() => toggle(c.livestock_id)} /></td>
										<td><strong>{c.eartag}</strong></td>
										<td>{c.pen.name}{c.block ? ` / ${c.block.name}` : ''}</td>
										<td>{label(SEX_LABEL, c.sex)}</td>
										<td class="r">{weight(c.weight_g)}</td>
										<td>
											<Badge tone={c.health_status === 'sick' ? 'danger' : 'success'}>{label(HEALTH_LABEL, c.health_status)}</Badge>
											{#if c.is_quarantined}<Badge tone="warning">Karantina{c.quarantine_day ? ` · hari ${c.quarantine_day}` : ''}</Badge>{/if}
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
				{#if overCapacity}
					<!-- TODO(design): peringatan kapasitas di sisi klien; server tetap penentu (422 out_of_range) -->
					<p class="note warn" role="status"><Icon name="circle-alert" size={16} /> Ternak terpilih ({selected.length}) melebihi sisa kapasitas blok tujuan ({destMeta?.remaining} ekor).</p>
				{/if}
			{/if}
		</div>
	</Card>

	{#if ready}
		<Card>
			<h2 class="sec">3 · Tempel Eartag</h2>
			<Field label="Daftar eartag (dipisah spasi, koma, atau baris baru)" hint="Eartag yang ada di daftar di atas akan dicentang.">
				{#snippet children(a)}<textarea id={a.id} rows="3" bind:value={pasted} aria-describedby={a.describedby}></textarea>{/snippet}
			</Field>
			<div class="paste-actions">
				<Button variant="secondary" onclick={applyPaste} disabled={pasted.trim() === '' || !candLoaded}>Pilih dari tempelan</Button>
				{#if pasteMsg}<span class="k-muted" role="status">{pasteMsg}</span>{/if}
			</div>
			<!-- TODO(design): tab Scan (kamera) belum dibuat; Scan QR/eartag ada di halaman Scan & Trace. -->
		</Card>
	{/if}

	<div class="actions">
		<Button type="submit" {busy}>Simpan Mutasi</Button>
		<Button variant="secondary" href="/transfers">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 1040px;
	}
	.banner {
		margin: 0;
	}
	.sec {
		margin: 0 0 16px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
	.seg-f {
		margin: 0;
		padding: 0;
		border: 0;
		min-width: 0;
	}
	.seg-f legend {
		padding: 0;
		margin-bottom: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.seg {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.seg label {
		display: flex;
		align-items: center;
		justify-content: center;
		text-align: center;
		min-height: var(--size-control);
		padding: 0 6px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 500 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.seg label.on {
		border-color: var(--color-brand-600);
		background: var(--color-brand-100);
		color: var(--color-brand-700);
	}
	.seg input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}
	.seg label:has(input:focus-visible) {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}
	.pad {
		display: grid;
		gap: 12px;
		padding: 0 20px 16px;
	}
	.tools {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: center;
	}
	.tools input[type='search'] {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
		min-width: 180px;
	}
	.chips {
		display: flex;
		gap: 6px;
	}
	.chips button {
		min-height: 44px;
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: 999px;
		background: var(--color-surface);
		font: 500 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.chips button.on {
		border-color: var(--color-brand-600);
		background: var(--color-brand-100);
		color: var(--color-brand-700);
	}
	.chk {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		font: 400 14px/20px var(--font-sans);
	}
	.tbl-wrap {
		overflow: auto;
		max-height: 420px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	th,
	td {
		padding: 8px 12px;
		text-align: left;
		border-bottom: var(--border-width) solid var(--color-border);
		white-space: nowrap;
	}
	th {
		position: sticky;
		top: 0;
		background: var(--color-surface-muted);
		font-weight: 600;
		font-size: 13px;
	}
	.r {
		text-align: right;
	}
	tr.sel {
		background: var(--color-brand-100);
	}
	td input[type='checkbox'] {
		width: 20px;
		height: 20px;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.note.warn {
		display: flex;
		gap: 6px;
		align-items: flex-start;
		margin-top: 12px;
		color: var(--color-warning);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.paste-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		align-items: center;
		margin-top: 12px;
	}
	.link-btn {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		text-decoration: underline;
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

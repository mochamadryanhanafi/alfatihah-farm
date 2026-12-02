<script lang="ts">
	import { date, weight } from '#lib/format/index';
	import Badge from '#lib/ui/Badge.svelte';
	import { CONDITION_LABEL, SEX_LABEL, STATUS_LABEL, conditionTone, label, statusTone } from './labels';
	import type { Livestock } from './types';

	let {
		rows,
		selectable = false,
		selected = $bindable([])
	}: {
		rows: readonly Livestock[];
		/** Tampilkan kotak centang pilih (aksi massal).  */
		selectable?: boolean;
		selected?: string[];
	} = $props();

	const allOnPage = $derived(rows.length > 0 && rows.every((r) => selected.includes(r.id)));
	function toggle(id: string, on: boolean) {
		selected = on ? (selected.includes(id) ? selected : [...selected, id]) : selected.filter((x) => x !== id);
	}
	function toggleAll(on: boolean) {
		const pageIds = rows.map((r) => r.id);
		selected = on ? [...new Set([...selected, ...pageIds])] : selected.filter((x) => !pageIds.includes(x));
	}
</script>

<!-- Header berkelompok: Identitas · Status · Lokasi · Bobot · Riwayat; kolom Eartag menempel di kiri (DESIGN.md §5.1). -->
<div class="wrap">
	<table>
		<thead>
			<tr class="groups">
				<th class="sticky" scope="colgroup" colspan="3">Identitas</th>
				<th scope="colgroup" colspan="3">Status</th>
				<th scope="colgroup" colspan="2">Lokasi</th>
				<th scope="colgroup">Bobot</th>
				<th scope="colgroup">Riwayat</th>
				<th scope="col" rowspan="2"><span class="sr">Aksi</span></th>
			</tr>
			<tr>
				<th class="sticky" scope="col">
					{#if selectable}<input class="pick" type="checkbox" checked={allOnPage} onchange={(e) => toggleAll(e.currentTarget.checked)} aria-label="Pilih semua ternak di halaman ini" />{/if}
					Eartag
				</th>
				<th scope="col">Ras</th>
				<th scope="col">Kelamin</th>
				<th scope="col">Status</th>
				<th scope="col">Kondisi</th>
				<th scope="col">Dikarantina</th>
				<th scope="col">Kandang</th>
				<th scope="col">Blok</th>
				<th scope="col" class="right">Bobot Terakhir</th>
				<th scope="col">Tgl Keluar</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as r (r.id)}
				<tr>
					<td class="sticky" data-label="Eartag">
						{#if selectable}<input class="pick" type="checkbox" value={r.id} checked={selected.includes(r.id)} onchange={(e) => toggle(r.id, e.currentTarget.checked)} aria-label="Pilih {r.eartag}" />{/if}
						<a class="tag" href="/animals/{r.id}">{r.eartag}</a>
					</td>
					<td data-label="Ras">{r.breed_name ?? '—'}</td>
					<td data-label="Kelamin">{label(SEX_LABEL, r.sex)}</td>
					<td data-label="Status"><Badge tone={statusTone(r.status)}>{label(STATUS_LABEL, r.status)}</Badge></td>
					<td data-label="Kondisi"><Badge tone={conditionTone(r.condition)}>{label(CONDITION_LABEL, r.condition)}</Badge></td>
					<td data-label="Dikarantina">{#if r.is_quarantined}<Badge tone="warning">Karantina</Badge>{:else}—{/if}</td>
					<td data-label="Kandang">{r.location?.pen_name ?? '—'}</td>
					<td data-label="Blok">{r.location?.block_code ?? '—'}</td>
					<td class="right" data-label="Bobot Terakhir">{r.last_weight_g === null ? '—' : weight(r.last_weight_g)}</td>
					<td data-label="Tgl Keluar">{r.exit_date ? date(r.exit_date) : '—'}</td>
					<td class="act" data-label=""><a href="/animals/{r.id}" aria-label="Lihat {r.eartag}">Lihat</a></td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.wrap {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: separate;
		border-spacing: 0;
		font: 400 14px/20px var(--font-sans);
	}
	th {
		padding: 8px 12px;
		background: var(--color-bg);
		border-bottom: var(--border-width) solid var(--color-border);
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		text-align: left;
		white-space: nowrap;
	}
	.groups th {
		border-bottom: 0;
		padding-bottom: 2px;
		font-size: 11px;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	td {
		padding: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.right {
		text-align: right;
	}
	.sticky {
		position: sticky;
		left: 0;
		z-index: 1;
		background: var(--color-surface);
		border-right: var(--border-width) solid var(--color-border);
	}
	th.sticky {
		background: var(--color-bg);
	}
	tbody tr:hover td {
		background: var(--color-bg);
	}
	.tag {
		font-weight: 600;
	}
	.pick {
		width: 20px;
		height: 20px;
		margin: 0 8px 0 0;
		vertical-align: middle;
	}
	.act a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		font-weight: 600;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}

	/* HP: satu kartu per baris, label dari judul kolom (DESIGN.md §3). */
	@media (max-width: 720px) {
		thead {
			display: none;
		}
		table,
		tbody {
			display: block;
		}
		tbody tr {
			display: grid;
			gap: 4px;
			padding: 12px;
			border-bottom: var(--border-width) solid var(--color-border);
		}
		td {
			display: flex;
			justify-content: space-between;
			align-items: center;
			gap: 16px;
			padding: 0;
			border: 0;
			white-space: normal;
			text-align: right;
		}
		td::before {
			content: attr(data-label);
			color: var(--color-text-secondary);
			text-align: left;
			flex: none;
		}
		td.sticky {
			position: static;
			border-right: 0;
			background: transparent;
		}
		tbody tr:hover td {
			background: transparent;
		}
		td.act::before {
			content: none;
		}
		td.act {
			justify-content: flex-end;
		}
	}
</style>

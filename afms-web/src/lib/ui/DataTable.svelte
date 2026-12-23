<script module lang="ts">
	export interface Column {
		key: string;
		label: string;
		align?: 'left' | 'right' | 'center';
		/** Lebar minimum kolom (CSS), mis. "120px". */
		min?: string;
		/** Sembunyikan kolom ini pada tampilan kartu HP. */
		hideOnMobile?: boolean;
	}
</script>

<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';

	let {
		columns,
		rows,
		rowKey,
		cell,
		head,
		footer
	}: {
		columns: Column[];
		rows: readonly T[];
		/** Kunci unik per baris (kunci ganda menjatuhkan halaman). Tanpa id unik, sertakan `index`. */
		rowKey: (row: T, index: number) => string;
		/** Isi satu sel. Kembalikan teks/markup; tautan aksi diletakkan di kolom terakhir. */
		cell: Snippet<[T, Column]>;
		/** Isi judul kolom (mis. kotak centang "pilih semua"); bawaan = `label`. */
		head?: Snippet<[Column]>;
		/** Baris kaki (mis. total sesuai saringan); opsional. */
		footer?: Snippet;
	} = $props();
</script>

<div class="wrap">
	<table>
		<thead>
			<tr>
				{#each columns as c (c.key)}
					<th scope="col" class={c.align ?? 'left'} style={c.min ? `min-width:${c.min}` : undefined}>{#if head}{@render head(c)}{:else}{c.label}{/if}</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each rows as r, i (rowKey(r, i))}
				<tr>
					{#each columns as c (c.key)}
						<td class="{c.align ?? 'left'}" class:hide={c.hideOnMobile} data-label={c.label}>{@render cell(r, c)}</td>
					{/each}
				</tr>
			{/each}
		</tbody>
		{#if footer}<tfoot>{@render footer()}</tfoot>{/if}
	</table>
</div>

<style>
	.wrap {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	th {
		padding: 10px 12px;
		background: var(--color-brand-tint);
		border-bottom: 2px solid var(--color-brand-line);
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--color-text-strong);
		white-space: nowrap;
	}
	td {
		padding: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		vertical-align: top;
		font-variant-numeric: tabular-nums;
	}
	.left {
		text-align: left;
	}
	.right {
		text-align: right;
	}
	.center {
		text-align: center;
	}
	tbody tr:hover {
		background: var(--color-brand-tint);
	}
	:global(tfoot td),
	:global(tfoot th) {
		font-weight: 700;
		background: var(--color-brand-tint);
		border-top: 2px solid var(--color-brand-line);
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
			gap: 16px;
			padding: 0;
			border: 0;
			text-align: right;
		}
		tbody tr:hover {
			background: transparent;
		}
		td::before {
			content: attr(data-label);
			font-weight: 600;
			color: var(--color-text-secondary);
			text-align: left;
			flex: none;
		}
		td.hide {
			display: none;
		}
	}
</style>

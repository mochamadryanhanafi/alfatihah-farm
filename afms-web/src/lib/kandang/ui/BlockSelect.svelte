<script lang="ts">
	import Field from './Field.svelte';
	import type { Lookup } from '../types';

	// Pemilih blok per kandang (`GET /v1/lookups/blocks` lewat /barns/options). Pilihan tidak disalin di klien: dimuat tiap kandang berganti.
	// `occupancy` hanya untuk Buat Mutasi (isi/maks + sisa kapasitas); Serah Terima WAJIB tanpa (hitung buta).
	let {
		penId,
		value = $bindable(''),
		name,
		label,
		emptyLabel,
		occupancy = false,
		excludeId = '',
		error,
		hint,
		onloaded
	}: {
		penId: string;
		value?: string;
		name: string;
		label: string;
		/** Teks opsi kosong; tanpa ini pemilih wajib (tanpa opsi kosong selain "Pilih blok"). */
		emptyLabel?: string;
		occupancy?: boolean;
		excludeId?: string;
		error?: string;
		hint?: string;
		onloaded?: (blocks: Lookup[]) => void;
	} = $props();

	let options = $state<Lookup[]>([]);
	let loading = $state(false);
	let failed = $state<string | null>(null);
	let seq = 0;

	$effect(() => {
		const pen = penId;
		const excl = excludeId;
		const occ = occupancy;
		const my = ++seq;
		if (!pen) {
			options = [];
			failed = null;
			loading = false;
			return;
		}
		loading = true;
		failed = null;
		const q = new URLSearchParams({ kind: 'blocks', pen_id: pen });
		if (occ) q.set('with_occupancy', 'true');
		if (excl) q.set('exclude_block_id', excl);
		fetch(`/barns/options?${q}`)
			.then(async (res) => {
				const j = (await res.json().catch(() => null)) as { ok: boolean; data?: Lookup[]; message?: string } | null;
				if (my !== seq) return;
				if (!res.ok || !j?.ok) {
					failed = j?.message ?? 'Daftar blok tidak dapat dimuat.';
					options = [];
				} else {
					options = j.data ?? [];
					if (value && !options.some((o) => o.id === value)) value = '';
					onloaded?.(options);
				}
			})
			.catch(() => {
				if (my === seq) {
					failed = 'Daftar blok tidak dapat dimuat. Periksa koneksi lalu coba lagi.'; // TODO(design)
					options = [];
				}
			})
			.finally(() => {
				if (my === seq) loading = false;
			});
	});

	const text = (o: Lookup): string => {
		const m = (o.meta ?? {}) as { code?: string; population?: number; capacity?: number; remaining?: number; is_quarantine?: boolean };
		const base = m.code ? `${o.label} (${m.code})` : o.label;
		if (!occupancy || m.capacity === undefined) return base;
		return `${base} · ${m.population}/${m.capacity} · sisa ${m.remaining} ekor${m.is_quarantine ? ' · blok karantina' : ''}`;
	};
</script>

<Field {label} error={error ?? failed ?? undefined} {hint}>
	{#snippet children(a)}
		<select id={a.id} {name} bind:value disabled={!penId || loading} aria-invalid={a.invalid} aria-describedby={a.describedby} aria-busy={loading}>
			<option value="">{loading ? 'Memuat blok…' : !penId ? 'Pilih kandang dulu' : (emptyLabel ?? 'Pilih blok')}</option>
			{#each options as o (o.id)}<option value={o.id} disabled={o.disabled}>{text(o)}</option>{/each}
		</select>
	{/snippet}
</Field>

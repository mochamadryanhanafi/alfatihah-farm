<script lang="ts">
	import { rupiah } from '#lib/format/index';
	import { kgToGrams, lossPreview } from '#lib/ternakform/forms';
	import { parseRupiah } from '#lib/kandang/formkit';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Section from '#lib/ternakform/Section.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived(form?.values ?? data.values);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);
	// 💰 hanya bila server mengirim harga bawaan (izin finance.view / mortality.approve).
	const showPrice = $derived(data.defaultPrice !== null);

	// svelte-ignore state_referenced_locally
	let weightKg = $state(v.death_weight_kg);
	// svelte-ignore state_referenced_locally
	let priceText = $state(v.price_per_kg);
	// Pratinjau lokal: rumus kontrak 02 §5.27; angka resmi dari server setelah disimpan.
	const loss = $derived.by(() => {
		const g = kgToGrams(weightKg.trim());
		const p = priceText.trim() ? parseRupiah(priceText) : data.defaultPrice;
		return g !== null && g > 0 && p !== null ? lossPreview(g, p) : null;
	});
</script>

<PageHeader title="Catat Kematian" subtitle="Ternak langsung keluar dari populasi dan catatan keluar dibuat otomatis. Aksi ini tidak dapat dibatalkan dari aplikasi." />

<FormShell banner={form?.banner} extra={form?.extra} reload={form?.reload} idem={data.idem} cancelHref="/mortalities" submitLabel="Simpan" multipart>
	<Section title="Data Kematian">
		<Fld label="Tanggal Kematian" required error={err.date}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="date" type="date" max={data.today} value={v.date} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Eartag" required error={err.eartag} hint="Cari lalu pilih ternak aktif.">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="eartag" lookup="livestock" params={{ status: 'active' }} valueKey="label" free value={v.eartag} placeholder="Cari eartag" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Bobot Saat Mati (kg)" required error={err.death_weight_g}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="death_weight_kg" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 26,4" bind:value={weightKg} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		{#if showPrice}
			<Fld label="Harga per Kg (Rp)" error={err.price_per_kg_amount} hint="Kosong = terisi dari pengaturan ({rupiah(data.defaultPrice ?? 0)}).">
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="price_per_kg" type="text" inputmode="numeric" autocomplete="off" bind:value={priceText} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
			<p class="loss" role="status" aria-live="polite">
				<span>Total Estimasi Kerugian (pratinjau)</span>
				<strong>{loss === null ? '—' : rupiah(loss)}</strong>
			</p>
		{/if}
		<!-- Saran dari master Penyebab Kematian; teks bebas tetap boleh (kontrak 02 §5.27: `cause` = teks). -->
		<!-- TODO(design): hint & placeholder teks baru, mengikuti pola "Penyakit / Keluhan" di Catat Kesehatan. -->
		<Fld label="Penyebab" required error={err.cause} hint="Pilih dari daftar atau ketik penyebab lain.">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="cause" lookup="mortality-causes" valueKey="label" free maxlength={120} value={v.cause} placeholder="Cari atau ketik penyebab" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Petugas" required error={err.officer_id}>
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="officer_id" lookup="employees" value={v.officer_id} text={v.officer_id__label} placeholder="Cari petugas" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Foto Bukti" error={err.photo_upload_id} hint="JPG, PNG, atau WebP, maksimal 5 MB.">
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="photo" type="file" accept="image/jpeg,image/png,image/webp" aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Catatan" error={err.notes} wide>
			{#snippet children({ id, describedby, invalid })}
				<textarea {id} name="notes" rows="2" maxlength="1000" aria-invalid={invalid} aria-describedby={describedby}>{v.notes}</textarea>
			{/snippet}
		</Fld>
	</Section>
</FormShell>

<style>
	.loss {
		display: grid;
		gap: 2px;
		align-content: end;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.loss strong {
		font: 700 20px/28px var(--font-sans);
		color: var(--color-text);
	}
</style>

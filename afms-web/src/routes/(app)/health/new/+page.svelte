<script lang="ts">
	import { STATUS_AFTER, STATUS_AFTER_LABEL } from '#lib/ternakform/forms';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Section from '#lib/ternakform/Section.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived(form?.values ?? data.values);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);
	const startEartags = $derived.by<string[]>(() => {
		try {
			return form?.values?.eartags_json ? (JSON.parse(form.values.eartags_json) as string[]) : data.eartags;
		} catch {
			return data.eartags;
		}
	});

	// svelte-ignore state_referenced_locally
	let statusAfter = $state(v.status_after || 'active');
	// svelte-ignore state_referenced_locally
	let penId = $state(v.quarantine_pen_id);
	// svelte-ignore state_referenced_locally
	let block = $state({ id: v.quarantine_block_id, label: v.quarantine_block_id__label });
</script>

<PageHeader title="Catat Kesehatan" subtitle="Satu catatan dapat memuat beberapa ternak; server membuat satu catatan per ternak." />

<FormShell banner={form?.banner} extra={form?.extra} reload={form?.reload} idem={data.idem} cancelHref="/health">
	<Section title="Ternak & Penanganan">
		<Fld label="Tanggal" required error={err.date}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="date" type="date" max={data.today} value={v.date} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Petugas" error={err.officer_id} hint="Kosong = pegawai milik akun Anda.">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="officer_id" lookup="employees" value={v.officer_id} text={v.officer_id__label} placeholder="Cari petugas" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Ternak (eartag)" required wide error={err.eartags} hint="Cari lalu pilih; ulangi untuk menambah (maksimal 50 ternak).">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="eartags" lookup="livestock" params={{ status: 'active' }} valueKey="label" multiple free values={startEartags} placeholder="Cari eartag" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Jenis Penanganan" required error={err.treatment_type_id}>
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="treatment_type_id" lookup="treatment-types" value={v.treatment_type_id} text={v.treatment_type_id__label} placeholder="Cari jenis penanganan" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Penyakit / Keluhan" error={err.complaint} hint="Boleh mengetik keluhan baru. Mengisi keluhan menandai ternak Sakit.">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="complaint" lookup="health-complaints" valueKey="label" free value={v.complaint} placeholder="Cari atau ketik keluhan" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Tindakan" error={err.action} wide>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="action" type="text" autocomplete="off" maxlength="255" value={v.action} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Obat" error={err.medicine_item_id} hint="Pilihan dari stok obat. Stok tidak dikurangi otomatis (dosis berupa teks).">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="medicine_item_id" lookup="stock-items" params={{ kind: 'medicine' }} value={v.medicine_item_id} text={v.medicine_item_id__label} placeholder="Cari obat" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Dosis" error={err.dose}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="dose" type="text" autocomplete="off" maxlength="60" placeholder="Contoh: 2 ml" value={v.dose} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
	</Section>

	<Section title="Status Sesudah Penanganan">
		<Fld label="Status" required error={err.status_after}>
			{#snippet children({ id, describedby, invalid })}
				<select {id} name="status_after" bind:value={statusAfter} aria-invalid={invalid} aria-describedby={describedby}>
					{#each STATUS_AFTER as k (k)}<option value={k}>{STATUS_AFTER_LABEL[k]}</option>{/each}
				</select>
			{/snippet}
		</Fld>
		{#if statusAfter === 'quarantine'}
			<Fld label="Kandang Karantina" required error={err.quarantine_pen_id}>
				{#snippet children({ id, describedby, invalid })}
					<LookupPicker
						{id}
						name="quarantine_pen_id"
						lookup="pens"
						value={v.quarantine_pen_id}
						text={v.quarantine_pen_id__label}
						placeholder="Cari kandang"
						{describedby}
						{invalid}
						onselect={(o) => {
							penId = o?.id ?? '';
							block = { id: '', label: '' };
						}}
					/>
				{/snippet}
			</Fld>
			<Fld label="Blok Karantina" required error={err.quarantine_block_id} hint="Hanya blok bertipe karantina.">
				{#snippet children({ id, describedby, invalid })}
					{#key penId}
						{#if penId}
							<LookupPicker
								{id}
								name="quarantine_block_id"
								lookup="blocks"
								params={{ pen_id: penId, with_occupancy: 'true', type: 'quarantine' }}
								filter={(o) => o.meta?.is_quarantine === true}
								value={block.id}
								text={block.label}
								placeholder="Cari blok karantina"
								{describedby}
								{invalid}
							/>
						{:else}
							<input {id} type="text" disabled placeholder="Pilih kandang dulu" aria-describedby={describedby} />
						{/if}
					{/key}
				{/snippet}
			</Fld>
		{/if}
	</Section>

	<Section title="Hasil" optional>
		<Fld label="Hasil / Catatan" error={err.result_notes} wide>
			{#snippet children({ id, describedby, invalid })}
				<textarea {id} name="result_notes" rows="2" maxlength="1000" aria-invalid={invalid} aria-describedby={describedby}>{v.result_notes}</textarea>
			{/snippet}
		</Fld>
	</Section>
</FormShell>

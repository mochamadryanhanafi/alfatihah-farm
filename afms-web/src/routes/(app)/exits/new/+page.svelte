<script lang="ts">
	import { MANUAL_EXIT, MANUAL_EXIT_LABEL } from '#lib/ternakform/forms';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Section from '#lib/ternakform/Section.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived(form?.values ?? data.values);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);
</script>

<PageHeader title="Catat Ternak Keluar" subtitle="Untuk keluar manual: hibah, pindah farm, atau lainnya. Terjual, dipotong, dan mati tercatat otomatis oleh modulnya." />

<FormShell banner={form?.banner} extra={form?.extra} reload={form?.reload} idem={data.idem} cancelHref="/exits">
	<Section title="Ternak & Jenis Keluar">
		<Fld label="Ternak" required wide error={err.livestock_id} hint="Hanya ternak aktif. Ternak yang dikarantina atau terikat Sales Order/jadwal potong ditolak server.">
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker {id} name="livestock_id" lookup="livestock" params={{ status: 'active' }} value={v.livestock_id} text={v.livestock_id__label} placeholder="Cari eartag" {describedby} {invalid} />
			{/snippet}
		</Fld>
		<Fld label="Jenis Keluar" required error={err.category}>
			{#snippet children({ id, describedby, invalid })}
				<select {id} name="category" aria-invalid={invalid} aria-describedby={describedby}>
					{#each MANUAL_EXIT as k (k)}<option value={k} selected={v.category === k}>{MANUAL_EXIT_LABEL[k]}</option>{/each}
				</select>
			{/snippet}
		</Fld>
		<Fld label="Tanggal Keluar" error={err.exit_date}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="exit_date" type="date" max={data.today} value={v.exit_date} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Bobot saat Keluar (kg)" error={err.exit_weight_g}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="exit_weight_kg" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 42,5" value={v.exit_weight_kg} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Tujuan" error={err.destination}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="destination" type="text" autocomplete="off" maxlength="120" value={v.destination} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Catatan" error={err.notes} wide>
			{#snippet children({ id, describedby, invalid })}
				<textarea {id} name="notes" rows="2" maxlength="1000" aria-invalid={invalid} aria-describedby={describedby}>{v.notes}</textarea>
			{/snippet}
		</Fld>
	</Section>
</FormShell>

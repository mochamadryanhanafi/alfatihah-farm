<script lang="ts">
	import { enhance } from '$app/forms';
	import FileField from '#lib/impor/FileField.svelte';
	import { submitWith } from '#lib/pengaturan/enhance';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import { logoForUpload } from '#lib/pengaturan/logo';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);

	const s = $derived(data.settings);
	const val = (name: string, fallback: string | number | null | undefined) => (form?.values?.[name] ?? String(fallback ?? '')) as string;
	const err = (name: string) => form?.errors?.[name];
	const kg = (g: number) => String(g / 1000).replace('.', ',');
</script>

<PageHeader title="Umum" subtitle="Identitas perusahaan pada dokumen cetak dan ambang batas operasional." />

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form?.saved ? 'Pengaturan disimpan.' : null} />

{#if !s}
	<EmptyState icon="circle-alert" title="Pengaturan tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/general">Coba lagi</Button>
	</EmptyState>
{:else}
	{#key s.version}
		<form method="POST" enctype="multipart/form-data" novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
			<input type="hidden" name="version" value={s.version} />
			<fieldset disabled={!data.canManage}>
				<div class="stack">
					<FormSection title="Identitas Perusahaan (kop dokumen)">
						<PgField label="Nama Perusahaan" name="company.name" required value={val('company.name', s.company.name)} error={err('company.name')} />
						<!-- TODO(design): label "Slogan / Tagline" & dua hint di bawah adalah teks baru (tidak ada di DESIGN.md). -->
						<PgField label="Slogan / Tagline" name="company.tagline" value={val('company.tagline', s.company.tagline)} error={err('company.tagline')} hint="Tampil di bawah nama perusahaan pada kop dokumen (invoice, kwitansi, nota, surat jalan, slip gaji)." />
						<PgField label="Alamat" name="company.address" kind="textarea" value={val('company.address', s.company.address)} error={err('company.address')} hint="Tulis alamat lengkap untuk kop: jalan/dusun, desa, kecamatan, kabupaten, kode pos, provinsi." />
						<PgField label="Info Rekening Pembayaran" name="company.payment_info" kind="textarea" value={val('company.payment_info', s.company.payment_info)} error={err('company.payment_info')} />
						<PgField label="Telepon/WhatsApp" name="company.phone" kind="tel" inputmode="tel" value={val('company.phone', s.company.phone)} error={err('company.phone')} />
						<PgField label="Email" name="company.email" kind="email" inputmode="email" value={val('company.email', s.company.email)} error={err('company.email')} />
						<div class="logo span">
							<span class="lbl">Logo</span>
							{#if s.company.logo}
								<img src={s.company.logo.url} alt="Logo perusahaan saat ini" />
								{#if data.canManage}<PgField label="Hapus logo" name="company.remove_logo" kind="checkbox" checked={form?.values?.['company.remove_logo'] === 'on'} />{/if}
							{:else}
								<p class="note">Belum ada logo.</p>
							{/if}
							{#if data.canManage}
								<!-- TODO(design): label "Ganti logo" & kalimat petunjuk kop PDF adalah teks baru. -->
								<FileField label={s.company.logo ? 'Ganti logo' : 'Unggah logo'} name="company.logo_file" accept="image/png,image/jpeg,image/webp" transform={logoForUpload} error={err('company.logo_file')} hint="PNG, JPEG, atau WebP, maksimal 2 MB. Logo tampil di kop semua dokumen PDF (invoice, kwitansi, nota timbang, surat jalan, slip gaji). Kosongkan bila tidak ingin mengganti." />
							{/if}
						</div>
					</FormSection>

					<FormSection title="Parameter Operasional" cols={3}>
						<PgField label="Awalan Animal ID" name="operations.animal_id_prefix" value={val('operations.animal_id_prefix', s.operations.animal_id_prefix)} error={err('operations.animal_id_prefix')} hint="Hanya memengaruhi kode ternak baru." />
						<PgField label="Batas Perubahan Bobot Tidak Wajar (%)" name="operations.weight_change_threshold_percent" inputmode="decimal" value={val('operations.weight_change_threshold_percent', s.operations.weight_change_threshold_percent)} error={err('operations.weight_change_threshold_percent')} />
						<PgField label="Bobot Maksimum per Ekor (kg)" name="operations.max_weight_kg" inputmode="decimal" value={val('operations.max_weight_kg', kg(s.operations.max_weight_g))} error={err('operations.max_weight_kg')} />
						<PgField label="Batas Peringatan Utilisasi Kandang (%)" name="operations.pen_utilization_warning_percent" inputmode="numeric" value={val('operations.pen_utilization_warning_percent', s.operations.pen_utilization_warning_percent)} error={err('operations.pen_utilization_warning_percent')} />
						<PgField label="Kapasitas blok default" name="operations.default_block_capacity" inputmode="numeric" value={val('operations.default_block_capacity', s.operations.default_block_capacity)} error={err('operations.default_block_capacity')} />
						<PgField label="Hampir Expired (hari)" name="operations.near_expiry_days" inputmode="numeric" value={val('operations.near_expiry_days', s.operations.near_expiry_days)} error={err('operations.near_expiry_days')} />
						<PgField label="Batasi penempatan di atas kapasitas" name="operations.enforce_block_capacity" kind="checkbox" checked={form?.values ? form.values['operations.enforce_block_capacity'] === 'on' : s.operations.enforce_block_capacity} />
						{#if data.hasMortalityPrice}
							<input type="hidden" name="has_mortality_price" value="1" />
							<PgField
								label="Harga Default Kematian (Rp/kg)"
								name="operations.mortality_default_price_per_kg_amount"
								inputmode="numeric"
								value={val('operations.mortality_default_price_per_kg_amount', s.operations.mortality_default_price_per_kg_amount ?? '')}
								error={err('operations.mortality_default_price_per_kg_amount')}
								hint="Dipakai sbg harga bawaan saat Catat Kematian (bisa diubah per kejadian). Kosongkan untuk pakai bawaan sistem (Rp 90.000/kg)."
							/>
						{/if}
					</FormSection>
				</div>
			</fieldset>
			{#if data.canManage}
				<div class="foot"><Button type="submit" icon="save" {busy}>Simpan Pengaturan</Button></div>
			{/if}
		</form>
	{/key}
{/if}

<style>
	.stack {
		display: grid;
		gap: 20px;
	}
	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		min-width: 0;
	}
	.foot {
		display: flex;
		gap: 8px;
	}
	.logo {
		display: grid;
		gap: 8px;
	}
	.lbl {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.logo img {
		max-width: 160px;
		max-height: 96px;
		object-fit: contain;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		padding: 8px;
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

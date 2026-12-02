<script lang="ts">
	import { enhance } from '$app/forms';
	import FileField from '#lib/impor/FileField.svelte';
	import { submitWith } from '#lib/pengaturan/enhance';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);

	const s = $derived(data.settings);
	const val = (name: string, fallback: string | number | null | undefined) => (form?.values?.[name] ?? String(fallback ?? '')) as string;
	const err = (name: string) => form?.errors?.[name];
	const signers = $derived(s ? ([['receiver', 'Penerima (Admin)', s.receipt.receiver], ['approver', 'Mengetahui (Manajer)', s.receipt.approver]] as const) : []);
</script>

<PageHeader title="Template Dokumen" subtitle="Informasi yang tampil di invoice, nota timbang, kwitansi, dan surat jalan." />

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form?.saved ? 'Pengaturan disimpan.' : null} />

{#if !s}
	<EmptyState icon="circle-alert" title="Pengaturan tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/templates">Coba lagi</Button>
	</EmptyState>
{:else}
	{#key s.version}
		<form method="POST" enctype="multipart/form-data" novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
			<input type="hidden" name="version" value={s.version} />
			<input type="hidden" name="has_chiller" value={data.hasChiller ? '1' : '0'} />
			<fieldset disabled={!data.canManage}>
				<div class="stack">
					<FormSection title="Rekening Pembayaran" cols={3}>
						<PgField label="Nama Bank" name="bank.name" value={val('bank.name', s.bank.name)} error={err('bank.name')} />
						<PgField label="Nomor Rekening" name="bank.account_number" inputmode="numeric" value={val('bank.account_number', s.bank.account_number)} error={err('bank.account_number')} />
						<PgField label="Atas Nama" name="bank.account_holder" value={val('bank.account_holder', s.bank.account_holder)} error={err('bank.account_holder')} />
					</FormSection>

					<FormSection title="Tanda Tangan & Catatan" cols={3}>
						<PgField label="Nama Penandatangan" name="signatory.name" value={val('signatory.name', s.signatory.name)} error={err('signatory.name')} />
						<PgField label="Jabatan/Keterangan" name="signatory.title" value={val('signatory.title', s.signatory.title)} error={err('signatory.title')} />
						<PgField label="Pajak Default Invoice (%)" name="default_tax_percent" inputmode="decimal" value={val('default_tax_percent', s.default_tax_percent)} error={err('default_tax_percent')} />
						<div class="span"><PgField label="Catatan Kaki Invoice" name="invoice_footer" kind="textarea" value={val('invoice_footer', s.invoice_footer)} error={err('invoice_footer')} /></div>
					</FormSection>

					<FormSection title="Kwitansi" cols={3}>
						<PgField label="Instagram" name="receipt.instagram" value={val('receipt.instagram', s.receipt.instagram)} error={err('receipt.instagram')} />
						<PgField label="No. HP Admin" name="receipt.admin_phone" kind="tel" inputmode="tel" value={val('receipt.admin_phone', s.receipt.admin_phone)} error={err('receipt.admin_phone')} />
						<PgField label="Catatan Kwitansi" name="receipt.note" kind="textarea" rows={2} value={val('receipt.note', s.receipt.note)} error={err('receipt.note')} />
						<div class="panels span">
							{#each signers as [who, title, signer] (who)}
								<Card>
									<h3>{title}</h3>
									<div class="col">
										<PgField label="Nama" name={`receipt.${who}.name`} value={val(`receipt.${who}.name`, signer.name)} error={err(`receipt.${who}.name`)} />
										<PgField label="Jabatan" name={`receipt.${who}.title`} value={val(`receipt.${who}.title`, signer.title)} error={err(`receipt.${who}.title`)} />
										{#if signer.signature}
											<img src={signer.signature.url} alt={`Tanda tangan ${title}`} />
											{#if data.canManage}<PgField label="Hapus tanda tangan" name={`receipt.${who}.remove_signature`} kind="checkbox" checked={form?.values?.[`receipt.${who}.remove_signature`] === 'on'} />{/if}
										{:else}
											<p class="note">Belum ada tanda tangan.</p>
										{/if}
										{#if data.canManage}
											<FileField label="Unggah tanda tangan" name={`receipt.${who}.signature_file`} accept="image/png,image/jpeg,image/webp" error={err(`receipt.${who}.signature_file`)} hint="PNG, JPEG, atau WebP, maksimal 1 MB." />
										{/if}
									</div>
								</Card>
							{/each}
						</div>
					</FormSection>

					<FormSection title="Pengiriman Chiller" cols={4}>
						{#if data.hasChiller}
							<PgField label="Tarif Chiller per Km" name="chiller.rate_per_km_amount" inputmode="numeric" suffix="Rp" value={val('chiller.rate_per_km_amount', s.chiller.rate_per_km_amount)} error={err('chiller.rate_per_km_amount')} />
							<PgField label="Tarif Lembur Driver per Jam" name="chiller.driver_overtime_rate_per_hour_amount" inputmode="numeric" suffix="Rp" value={val('chiller.driver_overtime_rate_per_hour_amount', s.chiller.driver_overtime_rate_per_hour_amount)} error={err('chiller.driver_overtime_rate_per_hour_amount')} />
						{/if}
						<PgField label="Jam Kerja Mulai" name="chiller.work_start_time" kind="time" value={val('chiller.work_start_time', s.chiller.work_start_time)} error={err('chiller.work_start_time')} />
						<PgField label="Jam Kerja Selesai" name="chiller.work_end_time" kind="time" value={val('chiller.work_end_time', s.chiller.work_end_time)} error={err('chiller.work_end_time')} />
					</FormSection>
				</div>
			</fieldset>
			{#if data.canManage}
				<div class="foot"><Button type="submit" {busy}>Simpan</Button></div>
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
	.panels {
		display: grid;
		gap: 16px;
		grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
	}
	h3 {
		margin: 0 0 12px;
		font: 600 15px/20px var(--font-sans);
	}
	.col {
		display: grid;
		gap: 12px;
	}
	img {
		max-width: 200px;
		max-height: 80px;
		object-fit: contain;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		padding: 6px;
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

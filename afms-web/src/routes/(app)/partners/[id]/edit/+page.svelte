<script lang="ts">
	import PartnerForm from '#lib/keuangan/PartnerForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Ubah Mitra" subtitle={data.partner.name} />

<!-- TODO(design): GET /v1/partners/{id} belum mengirim version/telepon/email/alamat/catatan/rekening (07 §6.14.1); tanpa `version` server menolak simpan. -->
<PartnerForm
	values={data.values}
	result={form}
	hidden={{ version: data.version === undefined ? '' : String(data.version), orig: data.orig }}
	cancelHref="/partners/{data.partner.id}"
	schemeNote="Skema tidak dapat diubah selama ada kontrak aktif."
/>

<script lang="ts">
	import PartnerForm from '#lib/keuangan/PartnerForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Tambah Mitra" subtitle="Pemilik ternak titipan/kerja sama. Kode mitra dibuat oleh server." />

<PartnerForm values={data.values} result={form} idem={data.idem} cancelHref="/partners" />

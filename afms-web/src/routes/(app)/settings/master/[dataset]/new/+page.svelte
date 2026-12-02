<script lang="ts">
	import MasterForm from '#lib/pengaturan/MasterForm.svelte';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="back" href={`/settings/master/${data.dataset.key}`}>← Kembali</a>
<PageHeader title={`Tambah ${data.dataset.label}`} subtitle="Kode boleh dikosongkan untuk kode otomatis." />
<Notices sample={data.sample} formError={form?.formError} sampleText="Endpoint master data belum tersedia di API, jadi data tidak dapat disimpan." />
<MasterForm dataset={data.dataset} {form} refOptions={data.refOptions} />

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
</style>

<script lang="ts">
	import Notices from '#lib/pengaturan/Notices.svelte';
	import RoleForm from '#lib/pengaturan/RoleForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="back" href="/settings/roles">← Kembali</a>
<PageHeader title="Tambah Role" subtitle="Tentukan hak akses per modul dan aksi." />
<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} sampleText="Endpoint role belum tersedia di API, jadi role tidak dapat disimpan." />
<RoleForm mode="create" catalog={data.catalog} {form} />

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
</style>

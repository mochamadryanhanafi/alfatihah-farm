<script lang="ts">
	import MasterForm from '#lib/pengaturan/MasterForm.svelte';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="back" href={`/settings/master/${data.dataset.key}`}>← Kembali</a>
<PageHeader title={data.record ? `Ubah ${data.dataset.label}` : data.dataset.label} subtitle={data.record?.name} />
<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} sampleText="Endpoint master data belum tersedia di API, jadi data tidak dapat disimpan." />

{#if !data.record}
	<EmptyState icon="circle-alert" title="Data tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href={`/settings/master/${data.dataset.key}`}>Kembali ke daftar</Button>
	</EmptyState>
{:else}
	{#key data.record.version}
		<MasterForm dataset={data.dataset} record={data.record} {form} refOptions={data.refOptions} canWrite={data.canWrite} />
	{/key}
{/if}

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
</style>

<script lang="ts">
	import Notices from '#lib/pengaturan/Notices.svelte';
	import RoleForm from '#lib/pengaturan/RoleForm.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="back" href="/settings/roles">← Kembali</a>
<PageHeader title={data.canManage ? 'Atur Role' : 'Hak Akses Role'} subtitle={data.role?.name} />
<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} sampleText="Endpoint role belum tersedia di API, jadi perubahan tidak dapat disimpan." />

{#if !data.role}
	<EmptyState icon="circle-alert" title="Role tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/roles">Kembali ke daftar</Button>
	</EmptyState>
{:else}
	{#key data.role.version}
		<RoleForm mode="edit" role={data.role} catalog={data.catalog} {form} canManage={data.canManage} />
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

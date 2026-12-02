<script lang="ts">
	import EmployeeForm from '#lib/tim/EmployeeForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Ubah ABK" subtitle={data.name} />
<!-- TODO(design): penempatan diubah lewat Perpindahan ABK (kontrak: placement tidak diterima di PATCH). -->
<EmployeeForm values={data.values} result={form} positions={data.positions} pens={data.pens} blocks={data.blocks} create={false} hasPhoto={data.hasPhoto} lookupFailed={data.lookupFailed} hidden={{ version: String(data.version) }} cancelHref="/employees/{data.id}" />

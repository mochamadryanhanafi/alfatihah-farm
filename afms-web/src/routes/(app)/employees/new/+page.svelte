<script lang="ts">
	import EmployeeForm from '#lib/tim/EmployeeForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Tambah ABK" subtitle="Tim kandang: identitas dan penempatan awal. Gaji pokok diatur di Detail ABK setelah disimpan." />
<EmployeeForm values={data.values} result={form} positions={data.positions} pens={data.pens} blocks={data.blocks} create lookupFailed={data.lookupFailed} idem={data.idem} cancelHref="/employees" />

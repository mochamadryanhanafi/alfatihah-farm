<script lang="ts">
	import CostForm from '#lib/keuangan/CostForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Input Biaya" subtitle="Catat biaya manual. Nomor dokumen dan kelompok biaya dibuat oleh server." />

<CostForm values={data.values} result={form} categories={data.categories} partners={data.partners} lookupSample={data.sample} idem={data.idem} cancelHref="/costs" />

<script lang="ts">
	import '#lib/kandang/kandang.css';
	import ItemForm from '#lib/kandang/ui/ItemForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="k-back" href="/feed">← Kembali</a>
<PageHeader title="Item Baru" subtitle="Daftarkan pakan, obat, vitamin, atau persediaan lain." />
<ItemForm mode="create" values={data.values} categories={data.categories} suppliers={data.suppliers} idem={data.idem} cancelHref="/feed" showPrice={data.showPrice} {form} />

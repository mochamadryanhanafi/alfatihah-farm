<script lang="ts">
	import '#lib/kandang/kandang.css';
	import ItemForm from '#lib/kandang/ui/ItemForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="k-back" href="/feed/{data.item.id}">← Kembali</a>
<PageHeader title="Ubah Item" subtitle="{data.item.code} · {data.item.name}" />
<ItemForm mode="edit" values={data.values} categories={data.categories} suppliers={data.suppliers} idem={data.idem} cancelHref="/feed/{data.item.id}" version={data.item.version} lockedPrice={data.lockedPrice} {form} />

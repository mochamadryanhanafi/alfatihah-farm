<script lang="ts">
	import TaskForm from '#lib/tim/TaskForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Tambah Tugas" subtitle="Jadwal operasional tim kandang." />
<TaskForm
	values={data.values}
	result={form}
	templates={data.templates}
	categories={data.categories}
	employees={data.employees}
	pens={data.pens}
	blocks={data.blocks}
	lookupFailed={data.lookupFailed}
	idem={data.idem}
	cancelHref="/tasks"
/>

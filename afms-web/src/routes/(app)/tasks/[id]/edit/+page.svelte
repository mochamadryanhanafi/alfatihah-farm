<script lang="ts">
	import TaskForm from '#lib/tim/TaskForm.svelte';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Ubah Tugas" subtitle={data.number} />
{#if data.locked}
	<p class="banner danger" role="alert">Tugas dengan status ini tidak dapat diubah.</p>
	<Button variant="secondary" href="/tasks/{data.id}">Kembali ke tugas</Button>
{:else}
<TaskForm
	values={data.values}
	result={form}
	templates={data.templates}
	categories={data.categories}
	employees={data.employees}
	pens={data.pens}
	blocks={data.blocks}
	lookupFailed={data.lookupFailed}
	hidden={{ version: String(data.version) }}
	cancelHref="/tasks/{data.id}"
/>
{/if}

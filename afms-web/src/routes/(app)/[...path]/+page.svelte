<script lang="ts">
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();
</script>

<PageHeader title={data.title} subtitle={data.group ?? undefined} />
<Card pad={false}>
	<EmptyState
		icon="settings"
		title="Halaman ini belum dibangun"
		description="Menu dan hak aksesnya sudah aktif; isi halaman menyusul sesuai urutan modul (afms-web/docs/SCOPE-WEB.md)."
	/>
</Card>

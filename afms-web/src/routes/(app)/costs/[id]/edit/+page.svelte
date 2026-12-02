<script lang="ts">
	import CostForm from '#lib/keuangan/CostForm.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Ubah Biaya" subtitle={data.expense.number} />

{#if data.blocked}
	<Card pad={false}>
		<EmptyState icon="circle-alert" title="Biaya ini tidak dapat diubah" description={data.blocked}>
			<Button href="/costs/{data.expense.id}">Kembali ke detail</Button>
		</EmptyState>
	</Card>
{:else}
	<CostForm
		values={data.values}
		result={form}
		categories={data.categories}
		partners={data.partners}
		lookupSample={data.sample}
		hidden={{ version: String(data.expense.version ?? ''), orig: data.orig }}
		cancelHref="/costs/{data.expense.id}"
	/>
{/if}

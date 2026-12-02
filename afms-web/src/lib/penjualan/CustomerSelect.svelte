<script lang="ts">
	// Select saringan customer (di dalam <FilterBar>); pilihan dari GET /v1/lookups/customers.
	let { options, value }: { options: { id: string; label: string }[]; value?: string } = $props();
</script>

{#if options.length > 0}
	<label>
		<span>Customer</span>
		<select name="customer_id">
			<option value="">Semua customer</option>
			{#each options as o (o.id)}<option value={o.id} selected={value === o.id}>{o.label}</option>{/each}
		</select>
	</label>
{/if}

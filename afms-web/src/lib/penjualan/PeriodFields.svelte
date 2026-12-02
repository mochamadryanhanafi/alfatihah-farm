<script lang="ts">
	import { PERIOD_OPTIONS } from './period';

	// Isian saringan periode + rentang tanggal (dipakai di dalam <FilterBar>). Tanggal terisi tanpa periode = rentang kustom.
	let { query }: { query: Record<string, string> } = $props();
</script>

<label>
	<span>Periode</span>
	<select name="period">
		{#each PERIOD_OPTIONS as p (p.key)}
			<option value={p.key} selected={(query.period ?? 'all') === p.key}>{p.label}</option>
		{/each}
	</select>
</label>
<label>
	<span>Tanggal Mulai</span>
	<input type="date" name="from" value={query.from ?? ''} />
</label>
<label>
	<span>Tanggal Akhir</span>
	<input type="date" name="to" value={query.to ?? ''} />
</label>

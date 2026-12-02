<script lang="ts">
	import { PERIOD_OPTIONS, type FinancePeriod } from './period';

	// Isian periode di dalam FilterBar (formulir GET). Tanggal hanya dipakai bila periode = Pilih Tanggal.
	let {
		period,
		from = '',
		to = '',
		options = PERIOD_OPTIONS
	}: {
		period: FinancePeriod;
		from?: string;
		to?: string;
		options?: { key: FinancePeriod; label: string }[];
	} = $props();
</script>

<label>
	<span>Periode</span>
	<select name="period">
		{#each options as o (o.key)}
			<option value={o.key} selected={o.key === period}>{o.label}</option>
		{/each}
	</select>
</label>
<label>
	<span>Tanggal Mulai</span>
	<input type="date" name="from" value={from} />
</label>
<label>
	<span>Tanggal Akhir</span>
	<input type="date" name="to" value={to} />
</label>

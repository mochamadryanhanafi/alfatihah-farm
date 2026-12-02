<script lang="ts">
	import { capacityTone, clampPercent } from './labels';

	let {
		percent,
		label,
		fill
	}: {
		/** Utilisasi (%) dari server; menentukan warna (hijau; amber ≥ 75%; merah ≥ 90%). */
		percent: number;
		label: string;
		/** Panjang isi bila berbeda dari `percent` (mis. lokasi: isi ÷ kapasitas). */
		fill?: number;
	} = $props();

	const tone = $derived(capacityTone(percent));
	const width = $derived(clampPercent(fill ?? percent));
</script>

<div class="bar" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(clampPercent(percent))}>
	<span class="fill {tone}" style="width:{width}%"></span>
</div>

<style>
	.bar {
		height: 8px;
		border-radius: 999px;
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: 999px;
	}
	.success {
		background: var(--color-success);
	}
	.warning {
		background: var(--color-warning);
	}
	.danger {
		background: var(--color-danger);
	}
</style>

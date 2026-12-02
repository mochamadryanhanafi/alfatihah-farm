<script lang="ts">
	let {
		shown,
		total,
		hasMore,
		nextHref,
		firstHref
	}: {
		/** Jumlah baris di halaman ini. */
		shown: number;
		total?: number;
		hasMore?: boolean;
		/** Tautan halaman berikutnya (kursor). */
		nextHref?: string;
		/** Tautan ke halaman pertama; hanya tampil bila sedang di halaman lanjutan. */
		firstHref?: string;
	} = $props();
</script>

<nav class="pg" aria-label="Halaman">
	<span class="info">
		{#if total !== undefined}Menampilkan {shown} dari {total.toLocaleString('id-ID')}{:else}Menampilkan {shown}{/if}
	</span>
	<span class="links">
		{#if firstHref}<a href={firstHref}>Halaman pertama</a>{/if}
		{#if hasMore && nextHref}<a class="next" href={nextHref} rel="next">Berikutnya</a>{/if}
	</span>
</nav>

<style>
	.pg {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 8px;
		padding: 12px 16px;
		border-top: var(--border-width) solid var(--color-border);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.links {
		display: flex;
		gap: 16px;
	}
	a {
		font: 600 14px/20px var(--font-sans);
		display: inline-flex;
		align-items: center;
		min-height: 36px;
	}
</style>

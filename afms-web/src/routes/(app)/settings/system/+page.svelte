<script lang="ts">
	import { dateTime } from '#lib/format/index';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();
	const i = $derived(data.info);
	const n = (v: number) => v.toLocaleString('id-ID');
</script>

<PageHeader title="Sistem" subtitle="Informasi teknis dan pemeliharaan." />

<Notices sample={data.sample} loadError={data.loadError} />

{#if !i}
	<EmptyState icon="circle-alert" title="Informasi sistem tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/system">Coba lagi</Button>
	</EmptyState>
{:else}
	<div class="two">
		<Card>
			<h2>Informasi Sistem</h2>
			<dl>
				<div><dt>Versi aplikasi</dt><dd>{i.app.build}</dd></div>
				<div><dt>Versi API (Go)</dt><dd>{i.app.api_version}</dd></div>
				<div><dt>Versi web (SvelteKit)</dt><dd>{data.webVersion}</dd></div>
				<div><dt>Database</dt><dd>{i.database.engine} {i.database.version} · {i.database.status === 'ok' ? 'Baik' : i.database.status}</dd></div>
				<div><dt>Lingkungan</dt><dd>{i.runtime.environment}</dd></div>
				<div><dt>Zona waktu</dt><dd>{i.runtime.time_zone}</dd></div>
				<div><dt>Waktu server</dt><dd>{dateTime(i.runtime.server_time)}</dd></div>
			</dl>
		</Card>
		<Card>
			<h2>Data & Pemeliharaan</h2>
			<dl>
				{#each i.data.counts as c (c.key)}
					<div><dt>{c.label}</dt><dd>{n(c.count)}</dd></div>
				{/each}
				<div><dt>Alert terakhir dibuat</dt><dd>{i.data.last_alert_at ? dateTime(i.data.last_alert_at) : '—'}</dd></div>
			</dl>
			<!-- TODO(design): tombol Bersihkan Cache tidak ada (API Go belum punya cache untuk dibersihkan; DESIGN.md §12.10). -->
			{#if i.maintenance_notes.length}
				<ul class="notes">
					{#each i.maintenance_notes as note (note)}<li>{note}</li>{/each}
				</ul>
			{/if}
		</Card>
	</div>
{/if}

<style>
	.two {
		display: grid;
		gap: 20px;
		grid-template-columns: 1fr;
	}
	@media (min-width: 900px) {
		.two {
			grid-template-columns: 1fr 1fr;
		}
	}
	h2 {
		margin: 0 0 16px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	dl {
		display: grid;
		gap: 0;
		margin: 0;
	}
	dl > div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding: 10px 0;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		text-align: right;
		font-weight: 500;
		overflow-wrap: anywhere;
	}
	.notes {
		margin: 16px 0 0;
		padding-left: 18px;
		color: var(--color-text-secondary);
		font: 400 14px/20px var(--font-sans);
	}
</style>

<script lang="ts">
	import { humanBytes, ROOT_GROUP } from '#lib/pengaturan/dummy';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();
	const l = $derived(data.listing);
	const n = (v: number) => v.toLocaleString('id-ID');
	const title = (name: string) => (name === ROOT_GROUP ? 'Berkas akar (README, _shared.json, validate.js)' : name);
	const href = (name: string) => `/settings/dummy-data/download?folder=${encodeURIComponent(name)}`;
</script>

<PageHeader title="Data Contoh" subtitle="Ekspor folder dummy-data (data fiktif untuk FakeRepository aplikasi Android) sebagai berkas ZIP." />

{#if !l.available}
	<EmptyState
		icon="circle-alert"
		title="Folder data contoh tidak tersedia di server ini"
		description="Folder dummy-data tidak ditemukan. Pada Docker, salin folder dummy-data ke sebelah docker-compose.prod.yml lalu jalankan ulang layanan web."
	/>
{:else}
	<div data-sveltekit-reload>
	<Card>
		<h2>Semua folder</h2>
		<p class="meta">{n(l.files)} berkas · {humanBytes(l.bytes)} (sebelum dikompres)</p>
		<p class="note">Data fiktif, bukan data donatur atau data nyata. Di dalam ZIP semua jalur diawali <code>dummy-data/</code>.</p>
		<Button href="/settings/dummy-data/download">Unduh semua (.zip)</Button>
	</Card>

	<Card>
		<h2>Per folder</h2>
		<ul class="list">
			{#each l.folders as f (f.name)}
				<li>
					<div>
						<strong>{title(f.name)}</strong>
						<span class="meta">{n(f.files)} berkas · {humanBytes(f.bytes)}</span>
					</div>
					<Button variant="secondary" href={href(f.name)}>Unduh</Button>
				</li>
			{/each}
		</ul>
	</Card>
	</div>
{/if}

<style>
	.meta {
		color: var(--color-text-muted, #666);
		font-size: 0.875rem;
	}
	.note {
		margin: 8px 0 16px;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.list li {
		align-items: center;
		border-top: 1px solid var(--color-border, #e5e5e5);
		display: flex;
		gap: 12px;
		justify-content: space-between;
		padding: 12px 0;
	}
	.list li:first-child {
		border-top: 0;
	}
	.list li div {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
</style>

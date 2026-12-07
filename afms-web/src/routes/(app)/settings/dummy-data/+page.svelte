<script lang="ts">
	import { enhance } from '$app/forms';
	import { humanBytes, ROOT_GROUP } from '#lib/pengaturan/dummy';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);
	const l = $derived(data.listing);
	const n = (v: number) => v.toLocaleString('id-ID');
	const title = (name: string) => (name === ROOT_GROUP ? 'Berkas akar (README, _shared.json, validate.js)' : name);
	const href = (name: string) => `/settings/dummy-data/download?folder=${encodeURIComponent(name)}`;
</script>

<PageHeader title="Data Contoh" subtitle="Ekspor atau unggah folder dummy-data (data fiktif untuk FakeRepository aplikasi Android) sebagai berkas ZIP." />

<Notices
	formError={form?.uploadError}
	success={form?.uploaded ? `Berhasil: ${n(form.uploaded)} berkas data contoh diunggah.` : null}
/>

{#if data.canUpload}
	<Card>
		<h2>Unggah ZIP</h2>
		<p class="note">
			Pilih ZIP berisi folder <code>dummy-data</code> (boleh dengan atau tanpa awalan <code>dummy-data/</code>). Hanya berkas
			<code>.json .md .txt .js .csv</code>, maksimal {data.maxUploadMb} MB. Isi folder saat ini <strong>diganti seluruhnya</strong>.
		</p>
		<form
			method="POST"
			action="?/upload"
			enctype="multipart/form-data"
			use:enhance={() => {
				busy = true;
				return async ({ update }) => {
					await update();
					busy = false;
				};
			}}
		>
			<div class="field"><input type="file" name="file" accept=".zip,application/zip" required aria-label="Berkas ZIP data contoh" /></div>
			{#if l.files > 0}
				<label class="check"><input type="checkbox" name="confirm" /> Ganti seluruh isi folder saat ini ({n(l.files)} berkas)</label>
			{/if}
			<Button type="submit" icon="upload" {busy}>Unggah</Button>
		</form>
	</Card>
{/if}

{#if !l.available}
	<EmptyState
		icon="circle-alert"
		title={data.canUpload ? 'Folder data contoh masih kosong' : 'Folder data contoh tidak tersedia di server ini'}
		description={data.canUpload ? 'Unggah ZIP di atas untuk mengisinya.' : 'Folder dummy-data tidak ditemukan di server.'}
	/>
{:else}
	<!-- Tautan unduhan harus memuat ulang halaman penuh: rute ini endpoint, bukan halaman SvelteKit. -->
	<div data-sveltekit-reload>
		<Card>
			<h2>Semua folder</h2>
			<p class="meta">{n(l.files)} berkas · {humanBytes(l.bytes)} (sebelum dikompres)</p>
			<p class="note">Data fiktif, bukan data donatur atau data nyata. Di dalam ZIP semua jalur diawali <code>dummy-data/</code>.</p>
			<Button href="/settings/dummy-data/download" icon="download">Unduh semua (.zip)</Button>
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
						<Button variant="secondary" href={href(f.name)} icon="download">Unduh</Button>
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
	.field,
	.check {
		display: block;
		margin: 0 0 12px;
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

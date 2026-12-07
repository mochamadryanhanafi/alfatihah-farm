<script lang="ts">
	import { enhance } from '$app/forms';
	import { page as pg } from '$app/state';
	import { date, dateTime } from '#lib/format/index';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import { firstHref, nextHref } from '#lib/pengaturan/paging';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import type { ApiToken } from '#lib/pengaturan/types';

	let { data, form } = $props();
	let busy = $state(false);
	let revoking = $state<string | null>(null);

	// Token baru ditampilkan SEKALI: hanya hidup selama `form` ini ada, tidak disalin ke storage mana pun.
	const created = $derived(form && 'created' in form ? form.created : null);
	let copied = $state(false);

	async function copy(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
		} catch {
			copied = false;
		}
	}

	const columns: Column[] = [
		{ key: 'name', label: 'Nama' },
		{ key: 'user', label: 'User' },
		{ key: 'created', label: 'Dibuat' },
		{ key: 'used', label: 'Terakhir Dipakai' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];

	function confirmRevoke(e: SubmitEvent, name: string) {
		// TODO(design): teks konfirmasi cabut token tidak ada di DESIGN.md.
		if (!confirm(`Hapus token "${name}"? Aplikasi yang memakai token ini langsung kehilangan akses.`)) e.preventDefault();
	}
</script>

<PageHeader title="Integrasi" subtitle="Token API untuk aplikasi Android/iOS atau sistem lain." />

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} sampleText="Endpoint token API belum tersedia di API, jadi daftar di bawah bukan data sebenarnya dan token tidak dapat dibuat." />

{#if created}
	<div class="banner ok" role="status">
		<Icon name="circle-alert" size={20} />
		<div class="grow">
			{#if created.secret}
				<p><strong>Token "{created.name}" dibuat.</strong> Salin sekarang: token ini hanya ditampilkan satu kali dan tidak dapat dilihat lagi.</p>
				<code class="secret" data-sensitive>{created.secret}</code>
				<div><Button variant="secondary" onclick={() => copy(created.secret ?? '')}>{copied ? 'Tersalin' : 'Salin token'}</Button></div>
			{:else}
				<p><strong>Token "{created.name}" dibuat.</strong> Token sudah pernah ditampilkan. Hapus token ini lalu buat ulang bila belum tersalin.</p>
			{/if}
		</div>
	</div>
{/if}

<div class="row">
	<Card>
		<h2>Buat Token API</h2>
		<form method="POST" action="?/create" novalidate use:enhance={submitWith((b) => (busy = b))} class="col">
			<PgField label="Nama perangkat/aplikasi" name="name" required value={form?.values?.name ?? ''} error={form?.errors?.name} />
			<PgField label="Kedaluwarsa (opsional)" name="expires_on" kind="date" value={form?.values?.expires_on ?? ''} error={form?.errors?.expires_on} hint="Besok sampai 365 hari ke depan; kosong = tidak kedaluwarsa." />
			<div><Button type="submit" {busy}>Buat Token</Button></div>
		</form>
		<div class="how">
			<h3>Cara pakai</h3>
			<p>Kirim token di header <code>Authorization: Bearer afms_pat_…</code>. Token bertindak sebagai pemilik dengan izin pemilik saat permintaan, dan terikat ke farm tempat dibuat.</p>
			<p>Token tidak dapat mengakses endpoint auth, user, role, atau pengaturan.</p>
		</div>
	</Card>

	<Card pad={false}>
		<h2 class="pad">Token Aktif</h2>
		{#if data.loadError && data.tokens.length === 0}
			<EmptyState icon="circle-alert" title="Token tidak dapat dimuat" description={data.loadError}>
				<Button variant="secondary" href="/settings/integrations">Coba lagi</Button>
			</EmptyState>
		{:else if data.tokens.length === 0}
			<EmptyState icon="circle-alert" title="Belum ada token API." />
		{:else}
			<DataTable {columns} rows={data.tokens} rowKey={(t: ApiToken) => t.id}>
				{#snippet cell(t: ApiToken, c)}
					{#if c.key === 'name'}
						<span class="nm">{t.name}</span><code class="pre">{t.prefix}…</code>
					{:else if c.key === 'user'}
						{t.user.name}
					{:else if c.key === 'created'}
						{dateTime(t.created_at)}
					{:else if c.key === 'used'}
						{t.last_used_at ? dateTime(t.last_used_at) : 'Belum pernah'}{#if t.expires_on}<span class="exp"> · kedaluwarsa {date(t.expires_on)}</span>{/if}
					{:else}
						<form method="POST" action="?/revoke" use:enhance={submitWith((b) => (revoking = b ? t.id : null))} onsubmit={(e) => confirmRevoke(e, t.name)}>
							<input type="hidden" name="id" value={t.id} />
							<Button type="submit" variant="danger" icon="trash" busy={revoking === t.id}><span class="sr-only">Hapus</span></Button>
						</form>
					{/if}
				{/snippet}
			</DataTable>
			<nav class="pgn" aria-label="Halaman">
				<span>Menampilkan {data.tokens.length}{data.page.total !== undefined ? ` dari ${data.page.total}` : ''}</span>
				<span>
					{#if pg.url.searchParams.get('cursor')}<a href={firstHref(new URL(pg.url.href))}>Halaman pertama</a>{/if}
					{#if (data.page as { next_cursor?: string | null }).next_cursor}<a href={nextHref(new URL(pg.url.href), String((data.page as { next_cursor?: string | null }).next_cursor))}>Berikutnya</a>{/if}
				</span>
			</nav>
		{/if}
	</Card>
</div>

<style>
	.row {
		display: grid;
		gap: 20px;
		grid-template-columns: 1fr;
		align-items: start;
	}
	@media (min-width: 900px) {
		.row {
			grid-template-columns: 1fr 2fr;
		}
	}
	h2 {
		margin: 0 0 16px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	h2.pad {
		margin: 0;
		padding: 16px 16px 12px;
	}
	h3 {
		margin: 0 0 6px;
		font: 600 14px/20px var(--font-sans);
	}
	.col {
		display: grid;
		gap: 16px;
	}
	.how {
		margin-top: 20px;
		padding: 12px 14px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-bg);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.how p {
		margin: 0 0 6px;
	}
	code {
		font: 500 13px/18px ui-monospace, SFMono-Regular, Menlo, monospace;
		overflow-wrap: anywhere;
	}
	.nm {
		display: block;
		font-weight: 500;
	}
	.pre,
	.exp {
		color: var(--color-text-secondary);
		font-size: 12px;
	}
	.banner.ok {
		margin-bottom: 16px;
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.grow {
		display: grid;
		gap: 8px;
		min-width: 0;
		flex: 1;
	}
	.grow p {
		margin: 0;
	}
	.secret {
		display: block;
		padding: 10px 12px;
		border: var(--border-width) solid var(--color-success-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		user-select: all;
	}
	.pgn {
		display: flex;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 8px;
		padding: 12px 16px;
		border-top: var(--border-width) solid var(--color-border);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.pgn a {
		margin-left: 16px;
		font-weight: 600;
	}
</style>

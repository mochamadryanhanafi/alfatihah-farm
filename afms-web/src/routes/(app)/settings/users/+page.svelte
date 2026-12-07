<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { dateTime } from '#lib/format/index';
	import { label, LANGUAGE_LABEL, USER_STATUS_LABEL, USER_STATUS_TONE } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import type { User } from '#lib/pengaturan/types';
	import { activeFilterCount, firstHref, nextHref } from '#lib/pengaturan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const q = $derived(data.query);
	const s = $derived(data.summary);
	const n = (v: number | undefined) => (v ?? 0).toLocaleString('id-ID');

	const columns: Column[] = [
		{ key: 'name', label: 'Nama' },
		{ key: 'email', label: 'Email' },
		{ key: 'role', label: 'Role' },
		{ key: 'farm', label: 'Farm', hideOnMobile: true },
		{ key: 'phone', label: 'No. HP', hideOnMobile: true },
		{ key: 'lang', label: 'Bahasa', hideOnMobile: true },
		{ key: 'login', label: 'Login Terakhir' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="User & Roles" subtitle="Akun pengguna, role, dan bahasa tampilannya.">
	{#snippet actions()}
		{#if data.canSeeRoles}<Button variant="secondary" href="/settings/roles">Hak Akses</Button>{/if}
		{#if data.canManage}<Button href="/settings/users/new">Tambah User</Button>{/if}
	{/snippet}
</PageHeader>

<Notices sample={data.sample} loadError={data.loadError} sampleText="Endpoint user belum tersedia di API, jadi daftar di bawah bukan data sebenarnya." />

{#if s.active_count !== undefined}
	<div class="stats">
		<StatCard label="Aktif" value={n(s.active_count)} tone="success" href="/settings/users?status=active" />
		<StatCard label="Diundang" value={n(s.invited_count)} href="/settings/users?status=invited" />
		<StatCard label="Nonaktif" value={n(s.inactive_count)} href="/settings/users?status=inactive" />
	</div>
{/if}

<FilterBar q={q.q ?? ''} placeholder="Cari nama atau email…" activeCount={activeFilterCount(q)} resetHref="/settings/users">
	{#if data.roles.length}
		<label>
			<span>Role</span>
			<select name="role_id">
				<option value="">Semua role</option>
				{#each data.roles as r (r.id)}<option value={r.id} selected={q.role_id === r.id}>{r.name}</option>{/each}
			</select>
		</label>
	{/if}
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(USER_STATUS_LABEL) as [k, l] (k)}<option value={k} selected={q.status === k}>{l}</option>{/each}
		</select>
	</label>
	<label>
		<span>Urutkan</span>
		<select name="sort">
			<option value="" selected={!q.sort}>Nama</option>
			<option value="-last_login_at" selected={q.sort === '-last_login_at'}>Login terakhir</option>
		</select>
	</label>
</FilterBar>

<div class:dim={loading} aria-busy={loading}>
	<Card pad={false}>
		{#if data.loadError && data.rows.length === 0}
			<EmptyState icon="circle-alert" title="User tidak dapat dimuat" description={data.loadError}>
				<Button variant="secondary" href={pg.url.pathname + pg.url.search}>Coba lagi</Button>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada user yang cocok" description="Tidak ada user yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="users" title="Belum ada user" description="Akun pengguna akan tampil di sini setelah ditambahkan.">
					{#if data.canManage}<Button href="/settings/users/new">Tambah User</Button>{/if}
				</EmptyState>
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(u: User) => u.id}>
				{#snippet cell(u: User, c)}
					{#if c.key === 'name'}
						<strong>{u.name}</strong>
					{:else if c.key === 'email'}
						{u.email}
					{:else if c.key === 'role'}
						{[...new Set(u.memberships.map((m) => m.role.name))].join(', ') || '—'}
					{:else if c.key === 'farm'}
						{u.memberships.map((m) => m.farm.name).join(', ') || '—'}
					{:else if c.key === 'phone'}
						{u.phone ?? '—'}
					{:else if c.key === 'lang'}
						{label(LANGUAGE_LABEL, u.language)}
					{:else if c.key === 'login'}
						{u.last_login_at ? dateTime(u.last_login_at) : 'Belum pernah'}
					{:else if c.key === 'status'}
						<Badge tone={USER_STATUS_TONE[u.status] ?? 'neutral'}>{label(USER_STATUS_LABEL, u.status)}</Badge>
					{:else if u.allowed_actions.includes('edit')}
						<span class="row-actions"><ActionLink icon="pencil" label={`Ubah ${u.name}`} href={`/settings/users/${u.id}`} /></span>
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(pg.url.href), data.page.next_cursor) : undefined}
				firstHref={q.cursor ? firstHref(new URL(pg.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>

<style>
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, 1fr);
		margin-bottom: 16px;
	}
	@media (min-width: 900px) {
		.stats {
			grid-template-columns: repeat(3, 1fr);
		}
	}
	.dim {
		opacity: 0.6;
		transition: opacity 0.15s;
	}
</style>

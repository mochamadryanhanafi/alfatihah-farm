<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let deleting = $state<string | null>(null);

	function confirmDelete(e: SubmitEvent, name: string) {
		// TODO(design): teks konfirmasi hapus role tidak ada di DESIGN.md.
		if (!confirm(`Hapus role "${name}"?`)) e.preventDefault();
	}
</script>

<PageHeader title="Hak Akses" subtitle="Hak akses diatur per role. Setiap perubahan tercatat di audit trail.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/settings/roles/new">Tambah Role</Button>{/if}
	{/snippet}
</PageHeader>

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form && 'deleted' in form ? 'Role dihapus.' : null} sampleText="Endpoint role belum tersedia di API, jadi kartu di bawah bukan data sebenarnya." />

{#if data.loadError && data.roles.length === 0}
	<EmptyState icon="circle-alert" title="Role tidak dapat dimuat" description={data.loadError}>
		<Button variant="secondary" href="/settings/roles">Coba lagi</Button>
	</EmptyState>
{:else if data.roles.length === 0}
	<Card>
		<EmptyState icon="users" title={data.query.q ? 'Tidak ada role yang cocok' : 'Belum ada role'} description={data.query.q ? 'Tidak ada role yang sesuai dengan pencarian.' : undefined} />
	</Card>
{:else}
	<ul class="grid">
		{#each data.roles as r (r.id)}
		{@const canEdit = data.canManage && r.allowed_actions.includes('edit')}
			<li>
				<Card>
					<div class="top">
						<h2>{r.name}</h2>
						{#if r.is_system}<Badge>bawaan</Badge>{/if}
					</div>
					<p class="desc">{r.description ?? 'Tanpa deskripsi.'}</p>
					<div class="foot">
						<span class="meta">{r.user_count} user · {r.permission_count} hak akses</span>
						<span class="acts">
							<a href={`/settings/roles/${r.id}`} aria-label={`${canEdit ? 'Atur' : 'Lihat'} ${r.name}`}>{canEdit ? 'Atur' : 'Lihat'}</a>
							{#if data.canManage && r.allowed_actions.includes('delete')}
								<form method="POST" action="?/delete" use:enhance={submitWith((b) => (deleting = b ? r.id : null))} onsubmit={(e) => confirmDelete(e, r.name)}>
									<input type="hidden" name="id" value={r.id} />
									<Button type="submit" variant="ghost" busy={deleting === r.id}>Hapus</Button>
								</form>
							{/if}
						</span>
					</div>
				</Card>
			</li>
		{/each}
	</ul>
{/if}

<style>
	.grid {
		display: grid;
		gap: 16px;
		margin: 0;
		padding: 0;
		list-style: none;
		grid-template-columns: 1fr;
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, 1fr);
		}
	}
	@media (min-width: 1200px) {
		.grid {
			grid-template-columns: repeat(4, 1fr);
		}
	}
	.top {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}
	h2 {
		font: 700 16px/22px var(--font-sans);
	}
	.desc {
		margin: 8px 0 16px;
		min-height: 40px;
		color: var(--color-text-secondary);
		font: 400 14px/20px var(--font-sans);
	}
	.foot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		flex-wrap: wrap;
		padding-top: 12px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.meta {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.acts {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.acts a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
	}
</style>

<script lang="ts">
	import { navigating } from '$app/state';
	import { label, SEARCH_GROUP_LABEL, searchHref } from '#lib/umum/labels';
	import { describeItem } from '#lib/umum/search';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const scopeText = $derived(data.scopes.map((s) => label(SEARCH_GROUP_LABEL, s)).join(', '));
	const r = $derived(data.result);
</script>

<PageHeader title="Pencarian" subtitle={data.q ? `Hasil untuk “${data.q}”` : undefined} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint pencarian belum tersedia di API, jadi hasil di bawah berasal dari data contoh terbatas.</span>
	</p>
{/if}

<!-- Form cari hanya di HP; di desktop memakai kotak cari topbar (DESIGN.md §13.3). -->
<form class="mobile" method="GET" action="/search" role="search">
	<input type="search" name="q" value={data.q} placeholder="Cari eartag, invoice, customer, LOT…" aria-label="Cari" minlength="2" maxlength="64" />
	<button type="submit">Cari</button>
</form>

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Pencarian tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href="/search?q={encodeURIComponent(data.q)}">Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if data.hint}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>{data.hint}</span>
		</p>
	{:else if !r}
		<Card pad={false}>
			<EmptyState icon="search" title="Cari di seluruh data" description={data.scopes.length ? `Mencari di: ${scopeText}.` : 'Akun Anda belum punya hak akses untuk pencarian.'} />
		</Card>
	{:else if r.total === 0 || r.groups.length === 0}
		<Card pad={false}>
			<EmptyState icon="search" title="Tidak ditemukan" description={`Pencarian mencakup ${r.scopes.length ? r.scopes.map((s) => label(SEARCH_GROUP_LABEL, s)).join(', ') : scopeText}.`} />
		</Card>
	{:else}
		<p class="sum" role="status">{r.total.toLocaleString('id-ID')} hasil untuk “{r.query}”</p>
		{#each r.groups as g (g.type)}
			<Card pad={false}>
				<h2>{label(SEARCH_GROUP_LABEL, g.type)} ({g.total})</h2>
				<ul>
					{#each g.items as item (item.id)}
						{@const v = describeItem(item)}
						{@const href = searchHref(item.type, item.id)}
						<li>
							{#if href}
								<a {href}>
									<strong>{v.title}</strong>
									<span class="desc">{v.description}</span>
									{#if v.badge}<Badge>{v.badge}</Badge>{/if}
								</a>
							{:else}
								<div class="row">
									<strong>{v.title}</strong>
									<span class="desc">{v.description}</span>
								</div>
							{/if}
						</li>
					{/each}
				</ul>
				{#if g.total > g.items.length}
					<p class="more">Menampilkan {g.items.length} dari {g.total}. Persempit kata pencarian untuk hasil yang lebih tepat.</p>
				{/if}
			</Card>
		{/each}
	{/if}
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.mobile {
		display: none;
		gap: 8px;
		margin-bottom: 16px;
	}
	.mobile input {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
	}
	.mobile button,
	.retry {
		min-height: 44px;
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	@media (max-width: 720px) {
		.mobile {
			display: flex;
		}
	}
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.sum {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	h2 {
		margin: 0;
		padding: 14px 16px;
		font: 600 16px/24px var(--font-sans);
		border-bottom: var(--border-width) solid var(--color-border);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li + li {
		border-top: var(--border-width) solid var(--color-border);
	}
	li a,
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 4px 16px;
		min-height: 44px;
		padding: 10px 16px;
		color: inherit;
		text-decoration: none;
	}
	li a:hover {
		background: var(--color-bg);
	}
	li a:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: -2px;
	}
	strong {
		font: 600 14px/20px var(--font-sans);
		color: var(--color-brand-700);
	}
	.desc {
		margin-left: auto;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.more {
		margin: 0;
		padding: 10px 16px;
		border-top: var(--border-width) solid var(--color-border);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

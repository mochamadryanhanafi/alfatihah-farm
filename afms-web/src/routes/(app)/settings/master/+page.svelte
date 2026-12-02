<script lang="ts">
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();
</script>

<PageHeader title="Master Data" subtitle="Data referensi yang dipakai seluruh modul." />

<Notices sample={data.sample} loadError={data.loadError} sampleText="Katalog master data belum tersedia di API, jadi jumlah data di bawah bukan data sebenarnya." />

{#if data.loadError && data.groups.length === 0}
	<EmptyState icon="circle-alert" title="Master data tidak dapat dimuat" description={data.loadError}>
		<Button variant="secondary" href="/settings/master">Coba lagi</Button>
	</EmptyState>
{:else}
	{#each data.groups as g (g.key)}
		<section aria-labelledby={`g-${g.key}`}>
			<h2 id={`g-${g.key}`}>{g.title}</h2>
			<ul class="cards">
				{#each g.items as d (d.key)}
					<li>
						<a href={`/settings/master/${d.key}`} class="card">
							<span class="nm">{d.label}</span>
							<span class="meta">{d.count.toLocaleString('id-ID')} data</span>
							<span class="arrow" aria-hidden="true"><Icon name="chevron-right" size={20} /></span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
	{#if data.elsewhere.length}
		<section aria-labelledby="g-lain">
			<h2 id="g-lain">Diatur di Menu Lain</h2>
			<ul class="cards">
				{#each data.elsewhere as e (e.href)}
					<li>
						<a href={e.href} class="card">
							<span class="nm">{e.label}</span>
							<span class="meta">Dikelola di menu {e.label}</span>
							<span class="arrow" aria-hidden="true"><Icon name="chevron-right" size={20} /></span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
{/if}

<style>
	section {
		margin-bottom: 24px;
	}
	h2 {
		margin: 0 0 12px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.cards {
		display: grid;
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
		grid-template-columns: 1fr;
	}
	@media (min-width: 640px) {
		.cards {
			grid-template-columns: repeat(2, 1fr);
		}
	}
	@media (min-width: 1100px) {
		.cards {
			grid-template-columns: repeat(4, 1fr);
		}
	}
	.card {
		position: relative;
		display: grid;
		gap: 2px;
		min-height: 64px;
		padding: 14px 44px 14px 16px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
	}
	.card:hover {
		border-color: var(--color-brand-600);
	}
	.nm {
		font-weight: 600;
	}
	.meta {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.arrow {
		position: absolute;
		right: 14px;
		top: 50%;
		transform: translateY(-50%);
		color: var(--color-text-secondary);
	}
</style>

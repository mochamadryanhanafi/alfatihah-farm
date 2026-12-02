<script lang="ts">
	import { activeTabHref, type SettingsTab } from './tabs';

	let { tabs, path }: { tabs: SettingsTab[]; path: string } = $props();
	const active = $derived(activeTabHref(tabs, path));
</script>

<nav class="tabs" aria-label="Pengaturan">
	<ul>
		{#each tabs as t (t.href)}
			<li>
				<a href={t.href} class:on={t.href === active} aria-current={t.href === active ? 'page' : undefined}>{t.title}</a>
			</li>
		{/each}
	</ul>
</nav>

<style>
	/* Bisa digeser menyamping di HP (DESIGN.md §12). */
	.tabs {
		margin-bottom: 20px;
		overflow-x: auto;
		border-bottom: var(--border-width) solid var(--color-border);
		scrollbar-width: thin;
	}
	ul {
		display: flex;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
		width: max-content;
		min-width: 100%;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-bottom: 3px solid transparent;
		color: var(--color-text-secondary);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		white-space: nowrap;
	}
	a:hover {
		color: var(--color-text);
	}
	a.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-600);
		background: var(--color-brand-100);
		border-top-left-radius: var(--radius-control);
		border-top-right-radius: var(--radius-control);
	}
</style>

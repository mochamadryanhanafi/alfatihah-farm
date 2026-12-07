<script lang="ts">
	import { firstHref, isActive, type NavGroup } from '#lib/nav';
	import Icon from './Icon.svelte';

	let { groups, path, onnavigate }: { groups: NavGroup[]; path: string; onnavigate?: () => void } = $props();

	const groupActive = (g: NavGroup) => (g.href ? isActive(g.href, path) : (g.items ?? []).some((i) => isActive(i.href, path)));
</script>

<nav aria-label="Menu utama">
	<ul>
		{#each groups as g (g.id)}
			<li>
				{#if g.items}
					<details open={groupActive(g)}>
						<summary class:active={groupActive(g)}>
							<Icon name={g.icon} />
							<span class="t">{g.title}</span>
							<span class="chev"><Icon name="chevron-down" size={16} /></span>
						</summary>
						<ul class="sub">
							{#each g.items as it (it.href)}
								<li>
									<a href={it.href} class:current={isActive(it.href, path)} aria-current={isActive(it.href, path) ? 'page' : undefined} onclick={onnavigate}>{it.title}</a>
								</li>
							{/each}
						</ul>
					</details>
				{:else}
					<a class="top" class:active={groupActive(g)} href={firstHref(g)} aria-current={groupActive(g) ? 'page' : undefined} onclick={onnavigate}>
						<Icon name={g.icon} />
						<span class="t">{g.title}</span>
					</a>
				{/if}
			</li>
		{/each}
	</ul>
</nav>

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	nav > ul {
		display: grid;
		gap: 2px;
	}
	summary,
	.top {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 0 12px;
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text);
		text-decoration: none;
		cursor: pointer;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary:hover,
	.top:hover {
		background: var(--color-surface-muted);
	}
	summary.active,
	.top.active {
		color: var(--color-brand-700);
	}
	.t {
		flex: 1;
	}
	.chev {
		display: inline-flex;
		transition: transform 0.15s;
	}
	details[open] .chev {
		transform: rotate(180deg);
	}
	.sub {
		display: grid;
		gap: 1px;
		padding: 2px 0 6px 34px;
	}
	.sub a {
		display: block;
		padding: 8px 12px;
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.sub a:hover {
		background: var(--color-surface-muted);
	}
	.sub a.current,
	.top.active {
		background: var(--gradient-accent-soft);
		color: var(--color-brand-700);
		font-weight: 600;
	}
</style>

<script lang="ts">
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';

	// Banner sukses sesudah aksi tulis: halaman tujuan membaca `?ok=<kode>` (diatur server action lewat redirect).
	// `{e}` di teks diganti `?e=` (mis. eartag). Teks dari kontrak 02 bila ada; selain itu TODO(design).
	let { messages }: { messages: Record<string, { text: string; link?: { href: string; label: string } }> } = $props();

	const m = $derived(messages[page.url.searchParams.get('ok') ?? '']);
	const e = $derived(page.url.searchParams.get('e') ?? '');
	const note = $derived(page.url.searchParams.get('note'));
</script>

{#if m}
	<p class="banner ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span>
			{m.text.replace('{e}', e)}
			{#if note}<br />{note}{/if}
			{#if m.link}<a href={m.link.href}>{m.link.label}</a>{/if}
		</span>
	</p>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	a {
		margin-left: 8px;
		font-weight: 600;
		color: inherit;
	}
</style>

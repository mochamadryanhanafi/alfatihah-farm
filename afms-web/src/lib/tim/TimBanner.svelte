<script lang="ts">
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import type { FormResult } from './forms';

	// Banner hasil form: galat (merah, role=alert) atau sukses (info, role=status). `stale_version` menawarkan muat ulang.
	let { result, action }: { result?: FormResult | null; action?: string } = $props();
	const shown = $derived(result && (action === undefined || result.action === action) ? result : null);
	const text = $derived(shown?.message ?? shown?.banner);
</script>

{#if shown && text}
	<p class="banner {shown.ok ? 'info' : 'danger'}" role={shown.ok ? 'status' : 'alert'}>
		<Icon name="circle-alert" size={20} />
		<span>
			{text}
			{#each shown.extra ?? [] as m (m)}<br />{m}{/each}
			{#if shown.code === 'stale_version' || shown.code === 'state_conflict'}
				<br /><a href={page.url.pathname} data-sveltekit-reload>Muat ulang halaman</a>
			{/if}
		</span>
	</p>
{/if}

<script lang="ts">
	import { page } from '$app/state';
	import SettingsTabs from '#lib/pengaturan/SettingsTabs.svelte';

	let { data, children } = $props();
</script>

<SettingsTabs tabs={data.tabs} path={page.url.pathname} />
{@render children()}

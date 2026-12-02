<script lang="ts">
	import '#lib/tokens.css';
	import '../app.css';

	let { children } = $props();
</script>

<svelte:head>
	<title>AFMS</title>
</svelte:head>

{@render children()}

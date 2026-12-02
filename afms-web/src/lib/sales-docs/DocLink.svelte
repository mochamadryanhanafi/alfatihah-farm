<script lang="ts">
	// Rujukan dokumen: tautan bila boleh dibuka, teks biasa tanpa tautan bila tidak (`can_open: false`).
	let { href, text }: { href: string | null; text: string } = $props();
</script>

{#if href}<a {href}>{text}</a>{:else}<span>{text}</span>{/if}

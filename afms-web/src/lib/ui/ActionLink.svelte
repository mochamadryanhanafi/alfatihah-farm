<script lang="ts">
	import Icon from './Icon.svelte';

	let {
		icon,
		label,
		href,
		type = 'button',
		danger = false,
		disabled = false,
		onclick
	}: {
		icon: string;
		/** Teks aksesibel (aria-label + tooltip) — WAJIB, menjelaskan aksinya persis seperti teks yang digantikan. */
		label: string;
		href?: string;
		type?: 'button' | 'submit';
		/** Aksi merusak (mis. Hapus, Batalkan, Tolak) — warna merah saat hover/fokus. */
		danger?: boolean;
		disabled?: boolean;
		onclick?: (e: MouseEvent) => void;
	} = $props();
</script>

{#if href}
	<a class="action-link" class:danger {href} aria-label={label} title={label}><Icon name={icon} size={18} /></a>
{:else}
	<button class="action-link" class:danger {type} {disabled} aria-label={label} title={label} {onclick}>
		<Icon name={icon} size={18} />
	</button>
{/if}

<!-- Gaya .action-link global di src/app.css (dipakai juga oleh FormDialog/ActionDialog trigger icon-only). -->

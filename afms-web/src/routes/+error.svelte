<script lang="ts">
	import { page } from '$app/state';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';

	// Judul + pesan mengikuti 01-inti-umum.md §4.1 (AFMS-014), disesuaikan untuk web.
	const MAP: Record<number, { title: string; text: string }> = {
		401: { title: 'Sesi berakhir', text: 'Demi keamanan, silakan masuk kembali untuk melanjutkan.' },
		403: { title: 'Tidak memiliki akses', text: 'Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.' },
		404: { title: 'Data tidak ditemukan', text: 'Halaman yang Anda buka mungkin sudah dihapus atau dipindahkan.' },
		503: { title: 'Sedang pemeliharaan', text: 'Sistem sedang diperbarui. Silakan coba lagi nanti.' }
	};
	const info = $derived(
		MAP[page.status] ?? { title: 'Server tidak dapat dihubungi', text: 'Coba lagi beberapa saat lagi.' }
	);
</script>

<svelte:head><title>{info.title} · AFMS</title></svelte:head>

<main>
	<EmptyState icon="circle-alert" title={info.title} description={page.error?.message && page.status !== 404 ? page.error.message : info.text}>
		<Button href={page.status === 401 ? '/login' : '/dashboard'}>{page.status === 401 ? 'Masuk' : 'Ke Dashboard'}</Button>
	</EmptyState>
</main>

<style>
	main {
		min-height: 100vh;
		display: grid;
		place-items: center;
	}
</style>

<script lang="ts">
	// Tautan atur kata sandi sekali pakai: hanya tampil di sini, tidak disimpan dan tidak di-log.
	let { url, failed = false }: { url: string; failed?: boolean } = $props();
</script>

<p class="banner info" role="status">
	<span
		>{failed ? 'Email gagal terkirim.' : 'Saluran email belum aktif.'} Sampaikan tautan atur kata sandi ini ke pengguna secara aman (hanya ditampilkan sekali):
		<code data-sensitive>{url}</code></span
	>
</p>

<style>
	code {
		overflow-wrap: anywhere;
	}
</style>

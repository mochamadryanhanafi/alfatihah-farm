<script lang="ts">
	// Pemindai kamera (DESIGN.md §13.1 butir 2). Memakai BarcodeDetector bawaan browser bila ada; tanpa dependensi baru.
	// Tanpa dukungan → pesan jelas dan pengguna mengetik kode manual.
	import { goto } from '$app/navigation';

	let open = $state(false);
	let message = $state<string | null>(null);
	let video = $state<HTMLVideoElement | null>(null);
	let stream: MediaStream | null = null;
	let timer: ReturnType<typeof setInterval> | null = null;

	function stop() {
		if (timer) clearInterval(timer);
		timer = null;
		stream?.getTracks().forEach((t) => t.stop());
		stream = null;
		open = false;
	}

	async function start() {
		message = null;
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		const Detector = (globalThis as any).BarcodeDetector;
		if (!Detector || !navigator.mediaDevices?.getUserMedia) {
			// TODO(design): teks galat pemindai kamera belum ada di DESIGN.md
			message = 'Kamera atau pembaca QR tidak didukung di browser ini. Ketik kodenya pada kolom di atas.';
			return;
		}
		try {
			stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false });
		} catch {
			message = 'Kamera tidak dapat dibuka. Izinkan akses kamera di pengaturan browser, atau ketik kodenya manual.';
			return;
		}
		open = true;
		await Promise.resolve();
		if (!video) return stop();
		video.srcObject = stream;
		await video.play().catch(() => {});
		const detector = new Detector({ formats: ['qr_code', 'code_128', 'ean_13', 'code_39'] });
		let busy = false;
		timer = setInterval(async () => {
			if (busy || !video) return;
			busy = true;
			try {
				const found = await detector.detect(video);
				const raw: string | undefined = found?.[0]?.rawValue;
				if (raw) {
					stop();
					await goto(`/scan?code=${encodeURIComponent(raw.trim())}&source=camera`);
				}
			} catch {
				/* bingkai gagal dibaca; coba lagi */
			}
			busy = false;
		}, 400);
	}

	$effect(() => () => stop());
</script>

<div class="cam">
	{#if open}
		<!-- svelte-ignore a11y_media_has_caption -->
		<video bind:this={video} playsinline muted aria-label="Pratinjau kamera pemindai"></video>
		<button type="button" class="btn" onclick={stop}>Tutup Kamera</button>
	{:else}
		<button type="button" class="btn" onclick={start}>Scan dengan Kamera</button>
	{/if}
	{#if message}<p class="msg" role="status">{message}</p>{/if}
</div>

<style>
	.cam {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	video {
		width: 100%;
		max-height: 320px;
		border-radius: var(--radius-card);
		background: var(--color-text);
		object-fit: cover;
	}
	.btn {
		min-height: 44px;
		padding: 0 16px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.msg {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

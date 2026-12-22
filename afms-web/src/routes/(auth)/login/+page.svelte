<script lang="ts">
	import { enhance } from '$app/forms';
	import { TERRACE_LAYERS, TERRACE_VIEWBOX } from '#lib/login/terraces';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';

	let { data, form } = $props();

	let busy = $state(false);
	let help = $state(false);
	// svelte-ignore state_referenced_locally
	let email = $state(form?.email ?? '');
</script>

<svelte:head><title>Masuk · AFMS</title></svelte:head>

<div class="split">
	<aside class="identity" aria-labelledby="login-farm-name">
		<!-- Pola "Terasering" (lib/login/terraces.ts): dekoratif, tanpa gambar raster. -->
		<svg class="terraces" viewBox="0 0 {TERRACE_VIEWBOX} {TERRACE_VIEWBOX}" aria-hidden="true" focusable="false">
			{#each TERRACE_LAYERS as layer}
				<path class={layer.kind} d={layer.d} />
			{/each}
		</svg>

		<div class="welcome">
			<p class="greeting">
				<span>Selamat datang di</span>
				<strong id="login-farm-name">Alfatihah Farm</strong>
			</p>
			<p class="motto">Dikelola Amanah, Tumbuh Berkah</p>
		</div>
	</aside>

	<main class="panel">
		<div class="card">
			<h1>Masuk ke Sistem</h1>
			<p class="sub">Silakan masuk menggunakan akun Anda.</p>

			{#if form?.message}
				<div class="banner danger" role="alert">
					<Icon name="circle-alert" size={20} />
					<span>{form.message}</span>
				</div>
			{/if}

			<form
				method="POST"
				use:enhance={() => {
					busy = true;
					return async ({ update }) => {
						await update({ reset: false });
						busy = false;
					};
				}}
			>
				<input type="hidden" name="next" value={data.next} />
				<TextField label="Email" name="email" type="email" bind:value={email} autocomplete="username" error={form?.fields?.email} />
				<TextField label="Password" name="password" type="password" autocomplete="current-password" reveal error={form?.fields?.password} />

				<div class="row">
					<label class="check"><input type="checkbox" name="remember" /> Ingat saya</label>
					<button type="button" class="link" aria-expanded={help} onclick={() => (help = !help)}>Lupa password?</button>
				</div>
				{#if help}
					<p class="banner info" role="status">Lupa password? Hubungi admin farm.</p>
				{/if}

				<Button type="submit" block {busy}>Masuk</Button>
			</form>
			<p class="foot">AFMS · Alfatihah Farm</p>
		</div>
	</main>
</div>

<style>
	.split {
		display: grid;
		/* Kolom formulir 45% di layar lebar, melebar sampai 50% (maks. 524px) di 901–1165px supaya kartu tidak terjepit. */
		grid-template-columns: minmax(0, 1fr) max(45%, min(50%, 524px));
		min-height: 100vh;
		min-height: 100dvh;
	}

	/* ---------- Sisi identitas: gradasi mawar → marun + pola terasering (nada --login-* di lib/tokens.css) ---------- */
	.identity {
		position: relative;
		isolation: isolate;
		overflow: hidden;
		container-type: inline-size;
		display: grid;
		align-content: start;
		padding: clamp(56px, 13vh, 160px) clamp(40px, 4.4vw, 64px) 64px;
		color: var(--color-on-brand);
		/* Ruang sapaan = teras teratas: nadanya sama dengan bidang teras, bukan latar kosong. */
		background: var(--login-tread-1);
	}
	/* Kotak gambar persegi di sudut kanan-bawah; kurvanya boleh melampaui kotak (overflow terlihat). */
	.terraces {
		position: absolute;
		right: 0;
		bottom: 0;
		z-index: -2;
		width: min(max(100%, 86vh), 100vh);
		aspect-ratio: 1;
		overflow: visible;
		pointer-events: none;
	}
	.terraces path {
		fill: none;
		vector-effect: non-scaling-stroke;
	}
	.terraces .tread-1 {
		fill: var(--login-tread-1);
	}
	.terraces .tread-2 {
		fill: var(--login-tread-2);
	}
	/* Tepi terjauh tiap teras membawa bibirnya (garis kontur). */
	.terraces .tread-3 {
		fill: var(--color-brand-deep);
		stroke: var(--login-lip);
		stroke-width: 1;
	}
	.terraces .row {
		stroke: var(--login-lip);
		stroke-width: 2;
		stroke-linecap: round;
		stroke-dasharray: 0.1 10;
	}
	/*
	 * Gradasi mawar → marun: selubung marun tua yang menipis ke arah sudut terang (kanan-bawah).
	 * Kotaknya 2,5× panel dan berjangkar di sudut terang, supaya bisa diskalakan dari sudut itu
	 * (satu-satunya gerak di halaman ini) tanpa pernah menyingkap tepi.
	 */
	.identity::before {
		content: '';
		position: absolute;
		inset: -150% 0 0 -150%;
		z-index: -1;
		pointer-events: none;
		background: radial-gradient(54% 50% at 100% 100%, transparent 8%, var(--login-veil-soft) 32%, var(--login-veil-mid) 56%, var(--login-veil-full) 88%);
		transform-origin: 100% 100%;
	}
	/*
	 * Fajar di ladang: terang merambat naik dari sudut kanan-bawah, sekali saat halaman dibuka. Hanya
	 * selubung yang bergerak (transform); sapaan dan pola sudah utuh sejak bingkai pertama.
	 */
	@media (prefers-reduced-motion: no-preference) {
		.identity::before {
			animation: dawn 1.2s cubic-bezier(0.16, 1, 0.3, 1) both;
		}
	}
	@keyframes dawn {
		from {
			transform: scale(0.75);
		}
	}

	.welcome {
		display: grid;
		gap: 20px;
	}
	.greeting {
		margin: 0;
		font: 400 36px / 1.08 var(--font-sans);
		/*
		 * Mengikuti lebar panel, dibatasi tinggi layar supaya di laptop pendek sapaan tetap di atas teras
		 * pertama. Sengaja deklarasi terpisah: peramban tanpa satuan cqi memakai 36px di atas.
		 */
		font-size: clamp(36px, min(9.6cqi, 7.6vh), 88px);
		letter-spacing: -0.022em;
		color: var(--color-warm-fixed);
	}
	.greeting span,
	.greeting strong {
		display: block;
	}
	.greeting strong {
		font-weight: 700;
		color: var(--color-on-brand);
	}
	.motto {
		margin: 0;
		font: 500 15px / 24px var(--font-sans);
		font-size: clamp(15px, 2.6cqi, 18px);
		color: var(--login-text-soft);
	}

	/*
	 * Peramban lama tanpa color-mix(): nada --login-* tidak terbentuk (bidang pola akan jatuh ke hitam
	 * dan latar menjadi transparan), jadi pola dan selubung disembunyikan dan sapaan berdiri di atas
	 * marun merek polos. Formulir tidak terpengaruh.
	 */
	@supports not (color: color-mix(in oklab, currentColor, transparent)) {
		.identity {
			background: var(--color-brand-deep);
		}
		.terraces,
		.identity::before {
			display: none;
		}
		.motto {
			color: var(--color-warm-fixed);
		}
	}

	.split :global(::selection) {
		background: var(--color-brand-100);
		color: var(--color-text);
	}
	.identity :global(::selection) {
		background: var(--color-warm-fixed);
		color: var(--color-brand-deep);
	}

	/* ---------- Sisi formulir ---------- */
	.panel {
		display: grid;
		place-items: center;
		padding: 32px 24px;
		background: var(--color-warm);
	}
	.card {
		width: 100%;
		max-width: 460px;
		/* minmax(0, …): isi (input + tombol lihat) boleh menyempit, jadi tidak ada luapan horizontal di 320px. */
		grid-template-columns: minmax(0, 1fr);
		accent-color: var(--color-brand-600);
		caret-color: var(--color-brand-600);
		display: grid;
		gap: 16px;
		padding: 32px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-warm-border);
		border-radius: var(--radius-card);
	}
	h1 {
		font: 700 24px/32px var(--font-sans);
	}
	.sub {
		margin: -8px 0 0;
		color: var(--color-text-secondary);
		text-wrap: balance;
	}
	form {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 16px;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.check {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
	}
	.link {
		border: 0;
		background: transparent;
		padding: 4px;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-brand-700);
		cursor: pointer;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.link:hover {
		text-decoration-thickness: 2px;
	}
	/* Kotak bantuan ikut irama jarak formulir (16px), tanpa margin bawaan paragraf. */
	p.banner {
		margin: 0;
	}
	.foot {
		margin: 0;
		text-align: center;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}

	/*
	 * ≤ 900px: bertumpuk. Pita identitas di atas kartu, disusun ulang (bukan potongan sudut desktop):
	 * sapaan di ruang tenang kiri-atas, teras naik dari dasar pita ke kanan. Pola dijangkarkan ke blok sapaan
	 * lewat "lutut" kurva terjauh (titik 640,402 di kotak gambar) yang diletakkan tepat di bawah-kanan blok teks,
	 * jadi pada lebar berapa pun garis pola tidak melewati teks.
	 */
	@media (max-width: 900px) {
		.split {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto 1fr;
		}
		.identity {
			--g: clamp(28px, 5.6vw, 40px); /* ukuran sapaan; pola ikut berskala dengannya */
			--knee-x: calc(20px + 8.9 * var(--g));
			--knee-y: calc(24px + 3.7 * var(--g));
			/* Tinggi pita mengikuti tinggi layar: sisa ruang setelah kartu utuh (≈ 488px), paling tinggi 30% layar. */
			min-height: clamp(152px, calc(100vh - 488px), 30vh);
			min-height: clamp(152px, calc(100svh - 488px), 30svh);
			padding: 24px 20px;
		}
		.terraces {
			/* Skala pilihan 16 × sapaan; diperbesar di pita lebar supaya kurva menutup sampai tepi kanan. */
			--s: max(calc(16 * var(--g)), calc((100vw - var(--knee-x)) / 0.54));
			right: auto;
			bottom: auto;
			left: calc(var(--knee-x) - 0.64 * var(--s));
			top: calc(var(--knee-y) - 0.402 * var(--s));
			width: var(--s);
		}
		/*
		 * Selubung pita = dua lapis: (1) elips marun penuh yang berpusat di sudut kiri-atas pita dan selalu
		 * menutup blok sapaan (jari-jarinya ikut ukuran sapaan), sehingga kontras teks tidak bergantung pada
		 * tinggi pita; (2) gradasi sudut terang yang sama dengan tata letak dua kolom. Pusat "60% 60%" = sudut
		 * kiri-atas pita di dalam kotak selubung 2,5×.
		 */
		.identity::before {
			background:
				radial-gradient(calc(29px + 12.2 * var(--g)) calc(35px + 4.8 * var(--g)) at 60% 60%, var(--login-veil-full) 100%, var(--login-veil-mid) 126%, var(--login-veil-soft) 152%, transparent 184%),
				radial-gradient(54% 50% at 100% 100%, transparent 8%, var(--login-veil-soft) 32%, var(--login-veil-mid) 56%, var(--login-veil-full) 88%);
		}
		.welcome {
			gap: 8px;
		}
		.greeting {
			font-size: var(--g);
			line-height: 1.14;
		}
		.motto {
			font-size: 14px;
			line-height: 20px;
		}
		.panel {
			place-items: start center;
			padding: 20px 16px 32px;
		}
	}
	/* Tablet potret: sisa ruang di bawah pita besar, jadi kartu dipusatkan di sana (di HP kartu menempel pita). */
	@media (min-width: 600px) and (max-width: 900px) and (min-height: 481px) {
		.panel {
			place-items: center;
		}
	}
	/* HP mendatar: pita dipadatkan supaya kolom isian segera terlihat. */
	@media (max-width: 900px) and (max-height: 480px) {
		.identity {
			--g: 24px;
			--knee-y: calc(16px + 3.9 * var(--g));
			min-height: 120px;
			padding: 16px 20px;
		}
	}
	@media (max-width: 480px) {
		.card {
			padding: 24px 20px;
		}
	}
</style>

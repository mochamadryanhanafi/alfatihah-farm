<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import '#lib/kandang/kandang.css';
	import type { HandoverValues } from '#lib/kandang/createforms';
	import type { FormErrors } from '#lib/kandang/formkit';
	import { SUPPLY_STATUS_LABEL } from '#lib/kandang/labels';
	import BlockSelect from '#lib/kandang/ui/BlockSelect.svelte';
	import Field from '#lib/kandang/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	// Formulir Serah Terima Shift (AFMS-208 / DESIGN §6.3): seksi Shift · Hitung Fisik · Catatan.
	// HITUNG BUTA: formulir tidak pernah menampilkan jumlah sistem (blok dimuat tanpa `with_occupancy`). Selisih dihitung server
	// dan menghasilkan dokumen SELISIH bila ≠ 0; hasilnya baru tampak di halaman detail setelah disimpan.
	// svelte-ignore state_referenced_locally
	const init = (form?.values ?? data.values) as HandoverValues;
	// svelte-ignore state_referenced_locally
	let penId = $state(init.pen_id);
	// svelte-ignore state_referenced_locally
	let blockId = $state(init.block_id);
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);
	const errors: FormErrors = $derived((form?.errors ?? {}) as FormErrors);
	const v: HandoverValues = $derived((form?.values ?? data.values) as HandoverValues);
	const supply = Object.entries(SUPPLY_STATUS_LABEL);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
</script>

<a class="k-back" href="/handovers">← Kembali</a>
<PageHeader title="Input Serah Terima" subtitle="Hitung fisik ternak di kandang/blok, lalu catat kondisi pakan dan air untuk shift berikutnya." />

<form method="POST" use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={key} />

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>{form.banner}{#each form.extra ?? [] as m (m)}<br />{m}{/each}</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Shift</h2>
		<div class="grid">
			<Field label="Tanggal" error={errors.date}>
				{#snippet children(a)}<input id={a.id} name="date" type="date" max={data.today} value={v.date} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Jam Serah Terima" error={errors.handover_time}>
				{#snippet children(a)}<input id={a.id} name="handover_time" type="time" value={v.handover_time} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Dari Shift" error={errors.from_shift_id}>
				{#snippet children(a)}
					<select id={a.id} name="from_shift_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih shift asal</option>
						{#each data.shifts as s (s.id)}<option value={s.id} selected={s.id === v.from_shift_id}>{s.label}{s.sublabel ? ` (${s.sublabel})` : ''}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Ke Shift" error={errors.to_shift_id}>
				{#snippet children(a)}
					<select id={a.id} name="to_shift_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih shift berikutnya</option>
						{#each data.shifts as s (s.id)}<option value={s.id} selected={s.id === v.to_shift_id}>{s.label}{s.sublabel ? ` (${s.sublabel})` : ''}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Petugas Menyerahkan" hint="Terkunci: pengguna yang masuk.">
				{#snippet children(a)}<input id={a.id} type="text" value={data.giver} readonly aria-describedby={a.describedby} />{/snippet}
			</Field>
			{#if data.receivers}
				<Field label="Petugas Menerima" error={errors.receiver_id}>
					{#snippet children(a)}
						<select id={a.id} name="receiver_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih petugas</option>
							{#each data.receivers as u (u.id)}<option value={u.id} selected={u.id === v.receiver_id}>{u.label}</option>{/each}
						</select>
					{/snippet}
				</Field>
			{:else}
				<!-- TODO(design): API belum punya lookup pengguna untuk peran tanpa user.view (kontrak 03 §6 A26). Sementara: isian ID pengguna. -->
				<Field label="Petugas Menerima (ID pengguna)" error={errors.receiver_id} hint="Daftar petugas belum tersedia untuk akun Anda. Isi ID pengguna penerima.">
					{#snippet children(a)}<input id={a.id} name="receiver_id" type="text" autocomplete="off" spellcheck="false" value={v.receiver_id} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{/if}
			<Field label="Kandang" error={errors.pen_id}>
				{#snippet children(a)}
					<select id={a.id} name="pen_id" bind:value={penId} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih kandang</option>
						{#each data.pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<BlockSelect {penId} bind:value={blockId} name="block_id" label="Blok" emptyLabel="Seluruh kandang" error={errors.block_id} />
		</div>
	</Card>

	<Card>
		<h2 class="sec">Hitung Fisik</h2>
		<div class="grid">
			<div class="wide big">
				<Field label="Jumlah fisik (ekor)" error={errors.physical_count} hint="Hitung ternak langsung di lokasi. Jumlah sistem tidak ditampilkan agar hitungan tidak terpengaruh.">
					{#snippet children(a)}<input id={a.id} name="physical_count" type="text" inputmode="numeric" autocomplete="off" value={v.physical_count} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			</div>
			<Field label="Sakit" error={errors.sick_count}>
				{#snippet children(a)}<input id={a.id} name="sick_count" type="text" inputmode="numeric" autocomplete="off" value={v.sick_count} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Dikarantina" error={errors.quarantine_count}>
				{#snippet children(a)}<input id={a.id} name="quarantine_count" type="text" inputmode="numeric" autocomplete="off" value={v.quarantine_count} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Mati" error={errors.dead_count}>
				{#snippet children(a)}<input id={a.id} name="dead_count" type="text" inputmode="numeric" autocomplete="off" value={v.dead_count} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Status Pakan" error={errors.feed_status}>
				{#snippet children(a)}
					<select id={a.id} name="feed_status" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						{#each supply as [k, text] (k)}<option value={k} selected={k === v.feed_status}>{text}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Status Air" error={errors.water_status}>
				{#snippet children(a)}
					<select id={a.id} name="water_status" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						{#each supply as [k, text] (k)}<option value={k} selected={k === v.water_status}>{text}</option>{/each}
					</select>
				{/snippet}
			</Field>
		</div>
		<p class="note">Jumlah sakit, dikarantina, dan mati hanya catatan pengamatan; tidak membuat catatan kesehatan atau kematian.</p>
	</Card>

	<Card>
		<h2 class="sec">Catatan</h2>
		<div class="stack">
			<Field label="Masalah (opsional, maksimal 500 karakter)" error={errors.issue}>
				{#snippet children(a)}<textarea id={a.id} name="issue" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.issue}</textarea>{/snippet}
			</Field>
			<Field label="Tindak Lanjut (opsional, maksimal 500 karakter)" error={errors.follow_up}>
				{#snippet children(a)}<textarea id={a.id} name="follow_up" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.follow_up}</textarea>{/snippet}
			</Field>
			<Field label="Catatan Lain (opsional, maksimal 500 karakter)" error={errors.notes}>
				{#snippet children(a)}<textarea id={a.id} name="notes" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes}</textarea>{/snippet}
			</Field>
		</div>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan Serah Terima</Button>
		<Button variant="secondary" href="/handovers">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 720px;
	}
	.banner {
		margin: 0;
	}
	.sec {
		margin: 0 0 16px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	.stack {
		display: grid;
		gap: 16px;
	}
	@media (min-width: 600px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
	.big :global(input) {
		min-height: 56px;
		font: 600 24px/32px var(--font-sans);
	}
	.note {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

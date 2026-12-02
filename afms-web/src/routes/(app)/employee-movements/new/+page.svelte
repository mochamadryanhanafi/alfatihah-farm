<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import type { FormResult } from '#lib/tim/forms';
	import { label, SHIFT_LABEL } from '#lib/tim/labels';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form: rawForm } = $props();
	const result = $derived(rawForm as FormResult | null | undefined);
	const v = $derived(result?.values ?? data.values);
	const errors = $derived(result?.errors ?? {});

	// svelte-ignore state_referenced_locally
	let employeeId = $state(v.employee_id ?? '');
	// svelte-ignore state_referenced_locally
	let pen = $state(v.pen_id ?? '');
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);

	const penBlocks = $derived(data.blocks.filter((b) => b.pen_id === pen));
	const chosen = $derived(data.employees.find((e) => e.id === employeeId));
	const current = $derived(chosen?.placement ?? chosen?.extra?.placement ?? null);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
	// Setiap perubahan isian = percobaan baru → kunci idempotensi baru; kirim ulang tanpa ubah isian memakai kunci yang sama.
	const rotateKey = () => (key = crypto.randomUUID());
</script>

<PageHeader title="Pindahkan ABK" subtitle="Penempatan baru berlaku mulai tanggal efektif. Riwayat perpindahan tidak dapat diubah.">
	{#snippet actions()}<Button variant="ghost" href="/employee-movements">Batal</Button>{/snippet}
</PageHeader>
<!-- TODO(design): kolom "Disetujui oleh" (DESIGN.md §7.3, seksi Penempatan Baru) tidak ada di kontrak POST /v1/employee-transfers; tidak ditampilkan. -->

{#if data.lookupFailed}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>Sebagian pilihan (ABK, kandang, atau blok) tidak dapat dimuat. Muat ulang halaman sebelum menyimpan.</span></p>
{/if}

<form method="POST" use:enhance={onSubmit} oninput={rotateKey} novalidate>
	<input type="hidden" name="idem" value={key} />
	<TimBanner {result} />

	<Card>
		<h2 class="sec">ABK &amp; Tanggal</h2>
		<div class="grid">
			<TimField label="ABK" error={errors.employee_id}>
				{#snippet children(a)}
					<select id={a.id} name="employee_id" bind:value={employeeId} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih ABK</option>
						{#each data.employees as e (e.id)}<option value={e.id} disabled={e.disabled}>{e.label}{e.sublabel ? ` — ${e.sublabel}` : ''}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Tanggal efektif" error={errors.effective_date} hint="Tidak boleh lebih awal dari perpindahan terakhir ABK ini.">
				{#snippet children(a)}
					<input id={a.id} name="effective_date" type="date" value={v.effective_date ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
				{/snippet}
			</TimField>
			<div class="wide origin" aria-live="polite">
				<span class="lbl">Penempatan saat ini (asal)</span>
				{#if !chosen}
					<span class="muted">Pilih ABK untuk melihat penempatan saat ini.</span>
				{:else if current}
					<span>{current.pen.name} · Blok {current.block.name} · {label(SHIFT_LABEL, current.shift)}</span>
				{:else}
					<span class="muted">Belum ditempatkan.</span>
				{/if}
			</div>
		</div>
	</Card>

	<Card>
		<h2 class="sec">Penempatan Baru</h2>
		<div class="grid">
			<TimField label="Kandang tujuan" error={errors.pen_id}>
				{#snippet children(a)}
					<select id={a.id} name="pen_id" bind:value={pen} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih kandang</option>
						{#each data.pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Blok tujuan" error={errors.block_id}>
				{#snippet children(a)}
					<select id={a.id} name="block_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih blok</option>
						{#each penBlocks as b (b.id)}<option value={b.id} selected={b.id === v.block_id}>{b.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Shift tujuan" error={errors.shift}>
				{#snippet children(a)}
					<select id={a.id} name="shift" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih shift</option>
						{#each Object.entries(SHIFT_LABEL) as [k, l] (k)}<option value={k} selected={k === v.shift}>{l}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Alasan" error={errors.reason} hint="Maksimal 500 karakter." wide>
				{#snippet children(a)}
					<textarea id={a.id} name="reason" rows="3" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.reason ?? ''}</textarea>
				{/snippet}
			</TimField>
		</div>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan Perpindahan</Button>
		<Button variant="secondary" href="/employee-movements">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 880px;
	}
	.banner {
		margin: 0 0 12px;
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
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
	.origin {
		display: grid;
		gap: 2px;
		padding: 10px 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
	}
	.lbl {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.muted {
		color: var(--color-text-secondary);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

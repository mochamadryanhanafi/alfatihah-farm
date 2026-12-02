<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import { monthLabel } from '#lib/tim/helpers';
	import type { FormResult } from '#lib/tim/forms';
	import { label, PAYROLL_SKIP_LABEL } from '#lib/tim/labels';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	// Buat Slip Gaji (DESIGN.md §7.5): dua kartu — Semua ABK Aktif (per bulan) | Satu ABK, Periode Bebas.
	// Slip `draft` bernomor GAJI-YYYY-MM-NNNN dibuat server; menjalankan ulang bulan yang sama tidak membuat slip ganda.
	type Out = FormResult & { created?: { id: string; employee: { id: string; name: string }; month: string }[]; skipped?: { employee: { id: string; name: string }; reason: string }[] };
	let { data, form: rawForm } = $props();
	const form = $derived(rawForm as Out | null | undefined);

	const res = (mode: string) => (form && form.action === mode ? form : null);
	const val = (mode: string, f: string, fallback = '') => (res(mode)?.values?.[f] ?? fallback);
	const err = (mode: string, f: string) => (res(mode) && !res(mode)!.ok ? res(mode)!.errors?.[f] : undefined);
	// svelte-ignore state_referenced_locally
	let keyAll = $state(data.idemAll);
	// svelte-ignore state_referenced_locally
	let keySingle = $state(data.idemSingle);
	let busy = $state<string | null>(null);

	const onSubmit = (mode: string): SubmitFunction => () => {
		busy = mode;
		return async ({ update }) => {
			await update({ reset: false });
			busy = null;
			// Sukses: percobaan berikutnya memakai kunci baru.
			if (form?.ok) {
				keyAll = crypto.randomUUID();
				keySingle = crypto.randomUUID();
			}
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
</script>

<PageHeader title="Buat Slip Gaji" subtitle="Komponen awal diambil dari gaji pokok ABK; lembur dan bonus performa diisi lewat Ubah." />

{#if data.lookupFailed}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>Daftar ABK tidak dapat dimuat. Muat ulang halaman sebelum menyimpan.</span></p>
{/if}

<div class="cards">
	<Card>
		<h2>Semua ABK Aktif (per bulan)</h2>
		<form method="POST" action="?/all_active" use:enhance={onSubmit('all_active')} oninput={() => (keyAll = crypto.randomUUID())} novalidate>
			<input type="hidden" name="idem" value={keyAll} />
			<TimBanner result={form} action="all_active" />
			<TimField label="Bulan" error={err('all_active', 'month')}>
				{#snippet children(a)}<input id={a.id} name="month" type="month" max={data.thisMonth} value={val('all_active', 'month', data.thisMonth)} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<TimField label="Catatan" optional error={err('all_active', 'note')} hint="Maksimal 300 karakter.">
				{#snippet children(a)}<input id={a.id} name="note" type="text" maxlength="300" value={val('all_active', 'note')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<Button type="submit" busy={busy === 'all_active'} disabled={busy !== null}>Buat Slip</Button>
		</form>
	</Card>

	<Card>
		<h2>Satu ABK, Periode Bebas</h2>
		<form method="POST" action="?/single" use:enhance={onSubmit('single')} oninput={() => (keySingle = crypto.randomUUID())} novalidate>
			<input type="hidden" name="idem" value={keySingle} />
			<TimBanner result={form} action="single" />
			<TimField label="ABK" error={err('single', 'employee_id')}>
				{#snippet children(a)}
					<select id={a.id} name="employee_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih ABK</option>
						{#each data.employees as e (e.id)}<option value={e.id} selected={val('single', 'employee_id') === e.id}>{e.label}{e.disabled ? ' (nonaktif)' : ''}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Tanggal mulai" error={err('single', 'period_from')}>
				{#snippet children(a)}<input id={a.id} name="period_from" type="date" value={val('single', 'period_from')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<TimField label="Tanggal selesai" error={err('single', 'period_to')}>
				{#snippet children(a)}<input id={a.id} name="period_to" type="date" value={val('single', 'period_to')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<TimField label="Catatan" optional error={err('single', 'note')} hint="Maksimal 300 karakter.">
				{#snippet children(a)}<input id={a.id} name="note" type="text" maxlength="300" value={val('single', 'note')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<Button type="submit" busy={busy === 'single'} disabled={busy !== null}>Buat Slip</Button>
		</form>
	</Card>
</div>

{#if form?.ok && form.created && form.skipped}
	<Card>
		<h2>Hasil</h2>
		<p class="sum" role="status">{form.message}</p>
		{#if form.created.length > 0}
			<ul class="plain">
				{#each form.created as c (c.id)}
					<li><a href="/payrolls/{c.id}">{c.employee.name}</a> · {monthLabel(c.month)}</li>
				{/each}
			</ul>
		{/if}
		{#if form.skipped.length > 0}
			<h3>Dilewati</h3>
			<ul class="plain">
				{#each form.skipped as s (s.employee.id)}
					<li>{s.employee.name} — {label(PAYROLL_SKIP_LABEL, s.reason)}</li>
				{/each}
			</ul>
		{/if}
		<p><a href="/payrolls?month={form.values?.month ?? ''}">Lihat daftar slip gaji</a></p>
	</Card>
{/if}

<style>
	.cards {
		display: grid;
		gap: 16px;
		margin-bottom: 16px;
		align-items: start;
	}
	@media (min-width: 900px) {
		.cards {
			grid-template-columns: 1fr 1fr;
		}
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	h3 {
		margin: 12px 0 8px;
		font: 600 14px/20px var(--font-sans);
	}
	form {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	form :global(.f) {
		width: 100%;
	}
	.sum {
		margin: 0 0 8px;
		font: 500 14px/20px var(--font-sans);
	}
	.plain {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 6px;
		font: 400 14px/20px var(--font-sans);
	}
</style>

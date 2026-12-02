<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { date, dateTime, rupiah } from '#lib/format/index';
	import { monthLabel } from '#lib/tim/helpers';
	import { label, PAYMENT_METHOD_LABEL, PAYROLL_STATUS_LABEL, PAYROLL_STATUS_TONE } from '#lib/tim/labels';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimDialog from '#lib/tim/TimDialog.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimScore from '#lib/tim/TimScore.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	let busy = $state<string | null>(null);
	let dlg = $state({ approve: false, pay: false, cancel: false });
	const submit = (key: string) => () => {
		busy = key;
		return async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
			await update({ reset: false });
			busy = null;
			if (result.type === 'success') dlg = { approve: false, pay: false, cancel: false };
		};
	};
	const err = (action: string, field: string) => (form && !form.ok && form.action === action ? form.errors?.[field] : undefined);
	const val = (action: string, field: string, fallback: string) => (form && form.action === action && form.values ? (form.values[field] ?? fallback) : fallback);
	$effect(() => {
		if (form && !form.ok && (form.action === 'approve' || form.action === 'pay' || form.action === 'cancel')) dlg[form.action] = true;
	});
	const p = $derived(data.payroll);

	// Komponen rincian: hanya yang dikirim API yang dirender (tidak pernah "Rp 0" pengganti field yang tak ada).
	const parts = $derived(
		p
			? ([
					['Gaji pokok', p.base_salary_amount, false],
					['Insentif', p.incentive_amount, false],
					['Lembur', p.overtime_amount, false],
					['Bonus performa', p.performance_bonus_amount, false],
					['Potongan', p.deduction_amount, true]
				] as [string, number | undefined, boolean][]).filter(([, v]) => v !== undefined)
			: []
	);
	// TODO(design): Slip PDF belum dibuat; slip: GET /v1/documents/payroll-slip/{id} belum final di kontrak.
</script>

{#if data.loadError || !p}
	<PageHeader title="Detail Gaji" />
	<TimLoadError title="Gaji tidak dapat dimuat" message={data.loadError ?? 'Data tidak ditemukan.'} href={page.url.pathname} />
{:else}
	<PageHeader title="Slip Gaji — {p.employee.name}" subtitle="Periode {monthLabel(p.month)}">
		{#snippet actions()}
			<Badge tone={PAYROLL_STATUS_TONE[p.status] ?? 'neutral'}>{label(PAYROLL_STATUS_LABEL, p.status)}</Badge>
			{#if data.canEdit}<Button variant="secondary" href="/payrolls/{p.id}/edit">Ubah</Button>{/if}
			{#if data.canApprove}<Button onclick={() => (dlg.approve = true)}>Setujui</Button>{/if}
			{#if data.canPay}<Button onclick={() => (dlg.pay = true)}>Bayar</Button>{/if}
			{#if data.canCancel}<Button variant="danger" onclick={() => (dlg.cancel = true)}>Batalkan</Button>{/if}
			<Button variant="ghost" href="/payrolls">Kembali ke daftar</Button>
		{/snippet}
	</PageHeader>

	{#if page.url.searchParams.get('diubah') === '1'}
		<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Slip gaji berhasil diubah.</span></p>
	{/if}
	{#if form?.ok}<TimBanner result={form} />{/if}

	{#if data.sample}<TimSampleBanner what="Endpoint Gaji Tim Kandang" />{/if}

	<div class="grid4">
		{#if p.total_amount !== undefined}<StatCard label="Total Diterima" value={rupiah(p.total_amount)} />{/if}
		<div class="score">
			<span class="lbl">Skor Performa</span>
			{#if p.performance_score !== null}<TimScore score={p.performance_score} />{:else}<strong>—</strong>{/if}
		</div>
		<StatCard label="Slip" value={p.has_slip ? 'Slip tersedia' : 'Belum ada slip'} />
	</div>

	<div class="two">
		<Card>
			<h3>Rincian</h3>
			{#if parts.length === 0}
				<p class="sub">Rincian komponen gaji belum tersedia.</p>
			{:else}
				<dl>
					{#each parts as [name, v, minus] (name)}
						<dt>{name}</dt>
						<dd class="num">{minus ? '− ' : ''}{rupiah(v as number)}</dd>
					{/each}
					{#if p.total_amount !== undefined}
						<dt class="tot">Total diterima</dt>
						<dd class="num tot">{rupiah(p.total_amount)}</dd>
					{/if}
				</dl>
			{/if}
		</Card>
		<Card>
			<h3>Informasi</h3>
			<dl>
				{#if p.number}<dt>Nomor</dt><dd>{p.number}</dd>{/if}
				{#if p.period_from && p.period_to}<dt>Rentang</dt><dd>{date(p.period_from)} – {date(p.period_to)}</dd>{/if}
				<dt>ABK</dt>
				<dd><a href="/employees/{p.employee.id}">{p.employee.name}</a></dd>
				<dt>Periode</dt>
				<dd>{monthLabel(p.month)}</dd>
				{#if p.approved_at}<dt>Disetujui</dt><dd>{dateTime(p.approved_at)}{p.approved_by_name ? ` · ${p.approved_by_name}` : ''}</dd>{/if}
				{#if p.paid_date}<dt>Dibayar</dt><dd>{date(p.paid_date)}{p.paid_by_name ? ` · ${p.paid_by_name}` : ''}</dd>{/if}
				{#if p.payment_method}<dt>Metode</dt><dd>{label(PAYMENT_METHOD_LABEL, p.payment_method)}</dd>{/if}
				{#if p.note}<dt>Catatan</dt><dd>{p.note}</dd>{/if}
				{#if p.cancelled_at}<dt>Dibatalkan</dt><dd>{dateTime(p.cancelled_at)}{p.cancel_reason ? ` — ${p.cancel_reason}` : ''}</dd>{/if}
			</dl>
		</Card>
	</div>
{/if}

{#if p && data.canApprove}
	<TimDialog bind:open={dlg.approve} title="Setujui Slip Gaji" description="Setelah disetujui, angka slip tidak dapat diubah kecuali slip dibatalkan.">
		<form method="POST" action="?/approve" use:enhance={submit('approve')} class="dform">
			<input type="hidden" name="version" value={p.version ?? 0} />
			<TimBanner result={form} action="approve" />
			<Button type="submit" busy={busy === 'approve'} disabled={busy !== null}>Setujui</Button>
		</form>
	</TimDialog>
{/if}
{#if p && data.canPay}
	<TimDialog bind:open={dlg.pay} title="Catat Pembayaran Gaji" description="Server mencatat pembayaran, membuat slip, dan memposting biaya Gaji ABK.">
		<form method="POST" action="?/pay" use:enhance={submit('pay')} class="dform" novalidate>
			<input type="hidden" name="version" value={p.version ?? 0} />
			<TimBanner result={form} action="pay" />
			<TimField label="Metode" error={err('pay', 'payment_method')}>
				{#snippet children(a)}
					<select id={a.id} name="payment_method" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih metode</option>
						{#each Object.entries(PAYMENT_METHOD_LABEL) as [k, l] (k)}<option value={k} selected={val('pay', 'payment_method', '') === k}>{l}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Tanggal bayar" error={err('pay', 'paid_date')}>
				{#snippet children(a)}<input id={a.id} name="paid_date" type="date" value={val('pay', 'paid_date', data.today)} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			<Button type="submit" busy={busy === 'pay'} disabled={busy !== null}>Simpan Pembayaran</Button>
		</form>
	</TimDialog>
{/if}
{#if p && data.canCancel}
	<TimDialog bind:open={dlg.cancel} title="Batalkan Slip Gaji" description={p.status === 'paid' ? 'Pembayaran dibatalkan dan biaya Gaji ABK yang diposting dibalik oleh server.' : 'Slip dibatalkan dan nomornya tidak dipakai ulang.'}>
		<form method="POST" action="?/cancel" use:enhance={submit('cancel')} class="dform" novalidate>
			<input type="hidden" name="version" value={p.version ?? 0} />
			<TimBanner result={form} action="cancel" />
			<TimField label="Alasan" error={err('cancel', 'reason')} hint="Minimal 5 karakter.">
				{#snippet children(a)}<textarea id={a.id} name="reason" rows="3" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{val('cancel', 'reason', '')}</textarea>{/snippet}
			</TimField>
			<Button type="submit" variant="danger" busy={busy === 'cancel'} disabled={busy !== null}>Batalkan Slip</Button>
		</form>
	</TimDialog>
{/if}

<style>
	.dform {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	.dform :global(.f) {
		width: 100%;
	}
	.grid4 {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.score {
		display: grid;
		gap: 6px;
		align-content: start;
		padding: 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	.lbl {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.two {
		display: grid;
		grid-template-columns: 2fr 1fr;
		gap: 16px;
		align-items: start;
	}
	h3 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 8px 16px;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
	}
	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}
	.tot {
		padding-top: 8px;
		border-top: var(--border-width) solid var(--color-border);
		font-weight: 700;
		color: var(--color-text);
	}
	.sub {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media (max-width: 720px) {
		.grid4,
		.two {
			grid-template-columns: 1fr;
		}
	}
</style>

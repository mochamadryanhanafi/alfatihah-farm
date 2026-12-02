<script lang="ts">
	import { enhance } from '$app/forms';
	import { date, rupiah } from '#lib/format/index';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import { INVOICE_STATUS_LABEL, label, PAYMENT_METHOD_LABEL, PAYMENT_METHOD_OPTIONS } from '#lib/sales-docs/labels';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	let busy = $state(false);

	// svelte-ignore state_referenced_locally
	let invoiceId = $state(form?.values?.invoice_id ?? data.invoiceId);
	// svelte-ignore state_referenced_locally
	let amount = $state(form?.values?.amount ?? '');
	const selected = $derived(data.invoices.find((i) => i.id === invoiceId));
	const errors = $derived(form?.errors ?? {});

	// Prefill nominal = sisa tagihan saat invoice dipilih (hanya bila ada nilainya; boleh diubah).
	function pick() {
		const o = data.invoices.find((i) => i.id === invoiceId);
		if (o?.outstanding_amount !== undefined) amount = String(o.outstanding_amount);
	}
	// svelte-ignore state_referenced_locally
	if (!form?.values && data.invoiceId) pick();

	const first = $derived(
		(['invoice_id', 'amount', 'payment_date', 'method', 'bank_account', 'reference_number', 'note'] as const).find((k) => errors[k])
	);
	$effect(() => {
		if (first) document.getElementById(`f-${first}`)?.focus();
	});
</script>

<PageHeader title="Terima Pembayaran" subtitle="Catat penerimaan pembayaran customer untuk sebuah invoice.">
	{#snippet actions()}<Button variant="ghost" href="/payments">Batal</Button>{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="pembayaran" />{/if}
{#if data.loadError}
	<p class="banner danger top" role="alert"><Icon name="circle-alert" size={20} /><span>{data.loadError}</span></p>
{/if}
{#if form?.banner}
	<p class="banner danger top" role="alert"><Icon name="circle-alert" size={20} /><span>{form.banner}</span></p>
{/if}

<form
	method="POST"
	novalidate
	use:enhance={() => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
		};
	}}
>
	<input type="hidden" name="idempotency_key" value={data.idempotencyKey} />

	<Card>
		<h2>Invoice yang Dibayar</h2>
		<div class="field">
			<label for="f-invoice_id">Invoice</label>
			<select id="f-invoice_id" name="invoice_id" bind:value={invoiceId} onchange={pick} aria-invalid={errors.invoice_id ? 'true' : undefined} aria-describedby={errors.invoice_id ? 'e-invoice_id' : undefined}>
				<option value="">Pilih invoice…</option>
				{#each data.invoices as i (i.id)}
					<option value={i.id} disabled={i.disabled}>{i.label} · {i.customer_name} · jatuh tempo {date(i.due_date)}</option>
				{/each}
			</select>
			{#if errors.invoice_id}<p class="err" id="e-invoice_id" role="alert"><Icon name="circle-alert" size={16} /> {errors.invoice_id}</p>{/if}
			{#if data.invoices.length > 0}
				<p class="hint">{data.invoices.length} invoice belum lunas · jatuh tempo terdekat di atas</p>
			{/if}
		</div>

		{#if selected && selected.total_amount !== undefined}
			<dl class="strip">
				<div><dt>Total invoice</dt><dd>{rupiah(selected.total_amount)}</dd></div>
				{#if selected.paid_amount !== undefined}<div><dt>Sudah dibayar</dt><dd>{rupiah(selected.paid_amount)}</dd></div>{/if}
				{#if selected.outstanding_amount !== undefined}<div><dt>Sisa tagihan</dt><dd>{rupiah(selected.outstanding_amount)}</dd></div>{/if}
			</dl>
		{/if}
		{#if selected}<p class="hint">Status: {label(INVOICE_STATUS_LABEL, selected.status)}</p>{/if}
	</Card>

	<Card>
		<h2>Detail Pembayaran</h2>
		<div class="grid">
			<div class="field">
				<label for="f-payment_date">Tanggal Bayar</label>
				<input id="f-payment_date" name="payment_date" type="date" max={data.today} value={form?.values?.payment_date ?? data.today} aria-invalid={errors.payment_date ? 'true' : undefined} aria-describedby={errors.payment_date ? 'e-payment_date' : undefined} />
				{#if errors.payment_date}<p class="err" id="e-payment_date" role="alert"><Icon name="circle-alert" size={16} /> {errors.payment_date}</p>{/if}
			</div>
			<div class="field">
				<label for="f-method">Metode</label>
				<select id="f-method" name="method" value={form?.values?.method ?? 'transfer'} aria-invalid={errors.method ? 'true' : undefined}>
					{#each PAYMENT_METHOD_OPTIONS as m (m)}<option value={m}>{label(PAYMENT_METHOD_LABEL, m)}</option>{/each}
				</select>
				{#if errors.method}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.method}</p>{/if}
			</div>
			<div class="field">
				<label for="f-amount">Nominal (Rp)</label>
				<input id="f-amount" name="amount" inputmode="numeric" autocomplete="off" bind:value={amount} aria-invalid={errors.amount ? 'true' : undefined} aria-describedby={errors.amount ? 'e-amount' : undefined} />
				{#if errors.amount}<p class="err" id="e-amount" role="alert"><Icon name="circle-alert" size={16} /> {errors.amount}</p>{/if}
				<p class="hint">Boleh melebihi sisa tagihan; kelebihan dicatat sebagai kelebihan bayar.</p>
			</div>
			<div class="field">
				<label for="f-bank_account">Rekening Tujuan</label>
				<input id="f-bank_account" name="bank_account" value={form?.values?.bank_account ?? ''} aria-invalid={errors.bank_account ? 'true' : undefined} />
				{#if errors.bank_account}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.bank_account}</p>{/if}
			</div>
			<div class="field">
				<label for="f-reference_number">No. Referensi</label>
				<input id="f-reference_number" name="reference_number" value={form?.values?.reference_number ?? ''} aria-invalid={errors.reference_number ? 'true' : undefined} />
				{#if errors.reference_number}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.reference_number}</p>{/if}
			</div>
			<div class="field wide">
				<label for="f-note">Catatan</label>
				<textarea id="f-note" name="note" rows="3">{form?.values?.note ?? ''}</textarea>
				{#if errors.note}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.note}</p>{/if}
			</div>
		</div>
		<!-- TODO(design): unggah Bukti Pembayaran (POST /v1/uploads multipart, purpose=payment_proof) belum dibuat: api() baru mengirim JSON. -->
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan Pembayaran</Button>
		<Button variant="secondary" href="/payments">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 16px;
		max-width: 880px;
	}
	.top {
		margin: 0 0 12px;
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	.field {
		display: grid;
		gap: 6px;
		align-content: start;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	input,
	select,
	textarea {
		min-height: var(--size-control);
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
	}
	textarea {
		padding: 8px 12px;
		resize: vertical;
	}
	[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	input:focus-visible,
	select:focus-visible,
	textarea:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 0;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.hint {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.strip {
		display: grid;
		gap: 8px;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		margin: 12px 0 0;
	}
	.strip div {
		display: grid;
		gap: 2px;
		padding: 10px 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
	}
	.strip dt {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.strip dd {
		margin: 0;
		font: 700 15px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	@media (max-width: 560px) {
		.strip {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
</style>

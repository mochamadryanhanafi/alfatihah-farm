<script lang="ts">
	import { weight } from '#lib/format/index';
	import type { ShipmentItem } from './types';

	// Isian sheet `Konfirmasi Diterima Customer` (kontrak §5.8): penerima, waktu, cara isi (per item / total saja), catatan.
	// Bobot diisi dalam kg (koma/titik); dikonversi ke gram di server action.
	let { items, errors }: { items: ShipmentItem[]; errors: Record<string, string> } = $props();
	let mode = $state<'per_item' | 'total_only'>('per_item');
</script>

<label class="f">
	<span>Nama penerima</span>
	<input name="recipient_name" type="text" maxlength="80" autocomplete="off" aria-invalid={errors.recipient_name ? 'true' : undefined} aria-describedby={errors.recipient_name ? 'e-recipient' : undefined} />
	{#if errors.recipient_name}<em id="e-recipient" class="err" role="alert">{errors.recipient_name}</em>{/if}
</label>

<label class="f">
	<span>Waktu diterima (opsional, bawaan: sekarang)</span>
	<input name="received_at" type="datetime-local" aria-invalid={errors.received_at ? 'true' : undefined} />
	{#if errors.received_at}<em class="err" role="alert">{errors.received_at}</em>{/if}
</label>

<fieldset class="modes">
	<legend>Cara mengisi</legend>
	<label><input type="radio" name="mode" value="per_item" bind:group={mode} /> Per item</label>
	<label><input type="radio" name="mode" value="total_only" bind:group={mode} /> Total saja</label>
	{#if errors.mode}<em class="err" role="alert">{errors.mode}</em>{/if}
</fieldset>

{#if mode === 'per_item'}
	{#if errors.items}<em class="err" role="alert">{errors.items}</em>{/if}
	<div class="items">
		{#each items as it, i (it.id)}
			<div class="it">
				<input type="hidden" name="item_id" value={it.id} />
				<div class="t">
					<strong>{it.title}</strong>
					<span class="m">Dikirim {it.shipped_qty} {it.unit} · {weight(it.shipped_weight_g)}</span>
				</div>
				<label class="f">
					<span>Qty diterima</span>
					<input name="qty_{it.id}" type="text" inputmode="decimal" aria-invalid={errors[`items.${i}.received_qty`] ? 'true' : undefined} />
					{#if errors[`items.${i}.received_qty`]}<em class="err" role="alert">{errors[`items.${i}.received_qty`]}</em>{/if}
				</label>
				<label class="f">
					<span>Bobot diterima (kg)</span>
					<input name="kg_{it.id}" type="text" inputmode="decimal" aria-invalid={errors[`items.${i}.received_weight_g`] ? 'true' : undefined} />
					{#if errors[`items.${i}.received_weight_g`]}<em class="err" role="alert">{errors[`items.${i}.received_weight_g`]}</em>{/if}
				</label>
			</div>
		{/each}
	</div>
{:else}
	<div class="it">
		<label class="f">
			<span>Total qty diterima</span>
			<input name="total_qty" type="text" inputmode="decimal" aria-invalid={errors.total_received_qty ? 'true' : undefined} />
			{#if errors.total_received_qty}<em class="err" role="alert">{errors.total_received_qty}</em>{/if}
		</label>
		<label class="f">
			<span>Total bobot diterima (kg)</span>
			<input name="total_kg" type="text" inputmode="decimal" aria-invalid={errors.total_received_weight_g ? 'true' : undefined} />
			{#if errors.total_received_weight_g}<em class="err" role="alert">{errors.total_received_weight_g}</em>{/if}
		</label>
	</div>
{/if}

<label class="f">
	<span>Catatan penerimaan (opsional)</span>
	<input name="note" type="text" maxlength="500" />
	{#if errors.note}<em class="err" role="alert">{errors.note}</em>{/if}
</label>

<style>
	.f {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	input[type='text'],
	input[type='datetime-local'] {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
	}
	input[aria-invalid='true'] {
		border-color: var(--color-danger);
	}
	.err {
		font-style: normal;
		font-weight: 500;
		color: var(--color-danger);
	}
	.modes {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		margin: 0;
		padding: 0;
		border: 0;
	}
	.modes legend {
		padding: 0;
		margin-bottom: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.modes label {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		font: 400 14px/20px var(--font-sans);
	}
	.items {
		display: grid;
		gap: 12px;
		max-height: 40vh;
		overflow-y: auto;
	}
	.it {
		display: grid;
		gap: 8px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		padding: 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
	}
	.t {
		grid-column: 1 / -1;
		display: grid;
	}
	.m {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>

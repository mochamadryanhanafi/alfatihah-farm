<script lang="ts">
	import { enhance } from '$app/forms';
	import type { WeighNoteLine } from './types';
	import { gramsToKgInput } from './weighnote';
	import Button from '#lib/ui/Button.svelte';
	import Field from './Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Editor rincian penimbangan untuk nota DRAFT lama (07 §6.13.2). Mengganti seluruh baris (1–200).
	// Validasi dilakukan API dan tampil per baris (`lines.N.eartag` / `lines.N.weight_g`) + banner umum.
	let {
		lines,
		onclose
	}: {
		lines: WeighNoteLine[];
		onclose: () => void;
	} = $props();

	type Row = { key: number; eartag: string; kg: string };
	let seq = 0;
	/* svelte-ignore state_referenced_locally */
	let rows = $state<Row[]>(lines.map((l) => ({ key: seq++, eartag: l.eartag, kg: gramsToKgInput(l.weight_g) })));
	let busy = $state(false);
	let message = $state<string | null>(null);
	let errors = $state<Record<string, string>>({});

	const add = () => (rows = [...rows, { key: seq++, eartag: '', kg: '' }]);
	const remove = (i: number) => (rows = rows.filter((_, k) => k !== i));
</script>

<form
	method="POST"
	action="?/saveLines"
	novalidate
	use:enhance={() => {
		busy = true;
		message = null;
		errors = {};
		return async ({ result, update }) => {
			busy = false;
			if (result.type === 'failure') {
				const d = (result.data ?? {}) as { message?: string; fields?: { field: string; message: string }[] };
				message = d.message ?? 'Aksi gagal. Coba lagi.';
				errors = Object.fromEntries((d.fields ?? []).map((f) => [f.field, f.message]));
				return;
			}
			await update();
			onclose();
		};
	}}
>
	{#if message}<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{message}</span></p>{/if}
	{#if errors.lines}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.lines}</p>{/if}

	<div class="rows">
		{#each rows as r, i (r.key)}
			<div class="row">
				<span class="no" aria-hidden="true">{i + 1}</span>
				<Field label="Eartag" id="ln-e-{r.key}" error={errors[`lines.${i}.eartag`]}>
					<input id="ln-e-{r.key}" name="eartag" bind:value={r.eartag} autocomplete="off" aria-invalid={errors[`lines.${i}.eartag`] ? 'true' : undefined} aria-describedby={errors[`lines.${i}.eartag`] ? `ln-e-${r.key}-err` : undefined} />
				</Field>
				<Field label="Bobot (kg)" id="ln-w-{r.key}" error={errors[`lines.${i}.weight_g`]}>
					<input id="ln-w-{r.key}" name="weight_kg" inputmode="decimal" bind:value={r.kg} autocomplete="off" aria-invalid={errors[`lines.${i}.weight_g`] ? 'true' : undefined} aria-describedby={errors[`lines.${i}.weight_g`] ? `ln-w-${r.key}-err` : undefined} />
				</Field>
				<button type="button" class="rm" onclick={() => remove(i)} aria-label="Hapus baris {i + 1}" disabled={busy}><Icon name="x" size={20} /></button>
			</div>
		{/each}
	</div>

	<div class="foot">
		<Button variant="secondary" onclick={add} disabled={busy}>Tambah Baris</Button>
		<span class="sp"></span>
		<Button variant="ghost" onclick={onclose} disabled={busy}>Batal</Button>
		<Button type="submit" {busy}>Simpan Rincian</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		padding: 16px;
	}
	.rows {
		display: grid;
		gap: 12px;
	}
	.row {
		display: grid;
		gap: 8px;
		grid-template-columns: 28px minmax(0, 1fr) minmax(0, 1fr) 44px;
		align-items: start;
	}
	.no {
		padding-top: 30px;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
		text-align: right;
	}
	.rm {
		margin-top: 26px;
		min-width: 44px;
		min-height: 44px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: center;
	}
	.sp {
		flex: 1;
	}
	.banner {
		margin: 0;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	@media (max-width: 560px) {
		.row {
			grid-template-columns: minmax(0, 1fr) 44px;
		}
		.no {
			display: none;
		}
	}
</style>

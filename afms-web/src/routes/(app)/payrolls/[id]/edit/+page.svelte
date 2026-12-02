<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import { PAYROLL_PART_LABEL } from '#lib/tim/forms';
	import { monthLabel } from '#lib/tim/helpers';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	// Ubah slip gaji draft (kontrak 07 §6.17.2). Total dihitung server (pokok + insentif + lembur + bonus − potongan).
	let { data, form } = $props();
	const v = $derived(form?.values ?? data.values);
	const errors = $derived(form?.errors ?? {});
	let busy = $state(false);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
	const parts = ['base_salary_amount', 'incentive_amount', 'overtime_amount', 'performance_bonus_amount', 'deduction_amount'] as const;
</script>

<PageHeader title="Ubah Slip Gaji" subtitle="{data.employeeName} · Periode {monthLabel(data.month)}" />

{#if data.locked}
	<TimBanner result={form} />
	<p class="banner danger" role="alert">Slip gaji yang sudah disetujui tidak dapat diubah. Batalkan lebih dulu.</p>
	<Button variant="secondary" href="/payrolls/{data.id}">Kembali ke slip</Button>
{:else}
<form method="POST" use:enhance={onSubmit} novalidate>
	<input type="hidden" name="version" value={data.version} />
	<TimBanner result={form} />
	<Card>
		<div class="grid">
			{#each parts as f (f)}
				<TimField label="{PAYROLL_PART_LABEL[f]} (Rp)" error={errors[f]}>
					{#snippet children(a)}<input id={a.id} name={f} type="text" inputmode="numeric" autocomplete="off" value={v[f] ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</TimField>
			{/each}
			<TimField label="Catatan" optional error={errors.note} hint="Maksimal 300 karakter." wide>
				{#snippet children(a)}<textarea id={a.id} name="note" rows="2" maxlength="300" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.note ?? ''}</textarea>{/snippet}
			</TimField>
		</div>
	</Card>
	<div class="actions">
		<Button type="submit" {busy}>Simpan</Button>
		<Button variant="secondary" href="/payrolls/{data.id}">Batal</Button>
	</div>
</form>
{/if}

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 880px;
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
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>

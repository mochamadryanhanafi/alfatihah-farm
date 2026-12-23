<script lang="ts">
	import { dateTime, rupiah } from '#lib/format/index';
	import ActionDialog from './ActionDialog.svelte';
	import type { ChillerDetails } from './chiller';
	import { toLocalInput } from './chiller';
	import { EXTRA_COST_KIND } from './fees';
	import Field from './Field.svelte';
	import Card from '#lib/ui/Card.svelte';

	// Lampiran Chiller (DESIGN.md §9.2/§9.5; kontrak 07 §6.13.4). Satu lampiran per Sales Order.
	// Jam lembur dan biaya DIHITUNG SERVER — kartu hanya menampilkan hasilnya.
	let {
		chiller,
		loadError,
		canEdit,
		version,
		hasInvoice
	}: {
		chiller: ChillerDetails | null;
		loadError: string | null;
		/** `edit_chiller` ada di `allowed_actions` respons GET chiller-details (server menyaring izin + status). */
		canEdit: boolean;
		/** `version` Sales Order (bukan lampiran). */
		version: number;
		/** SO sudah punya invoice → alasan perubahan wajib. */
		hasInvoice: boolean;
	} = $props();

	const hidden = $derived({ version: String(version) });
	const reasonHint = $derived(hasInvoice ? 'Wajib karena sales order sudah punya invoice.' : 'Opsional.');
</script>

<Card>
	<div class="head">
		<h2 class="h">Lampiran Chiller</h2>
		{#if canEdit}
			<div class="btns">
				<ActionDialog
					name="chiller-edit"
					label={chiller ? 'Ubah Lampiran' : 'Isi Lampiran'}
					triggerVariant="secondary"
					title="Lampiran rincian biaya mobil chiller"
					description="Jam lembur dan biaya dihitung otomatis oleh server dari rute, jarak, serta jam berangkat dan kembali (waktu WIB)."
					action="?/chillerSave"
					confirmLabel="Simpan Lampiran"
					variant="primary"
					{hidden}
				>
					{#snippet children({ errors })}
						<Field label="Rute" id="ch-route" error={errors.route}>
							<input id="ch-route" name="route" value={chiller?.route ?? ''} autocomplete="off" aria-invalid={errors.route ? 'true' : undefined} aria-describedby={errors.route ? 'ch-route-err' : undefined} />
						</Field>
						<Field label="Jarak (km)" id="ch-distance" error={errors.distance_km}>
							<input id="ch-distance" name="distance_km" inputmode="decimal" autocomplete="off" value={chiller?.distance_km?.replace('.', ',') ?? ''} aria-invalid={errors.distance_km ? 'true' : undefined} aria-describedby={errors.distance_km ? 'ch-distance-err' : undefined} />
						</Field>
						<Field label="Jam Berangkat (WIB)" id="ch-depart" error={errors.depart_at}>
							<input id="ch-depart" name="depart_at" type="datetime-local" value={toLocalInput(chiller?.depart_at)} aria-invalid={errors.depart_at ? 'true' : undefined} aria-describedby={errors.depart_at ? 'ch-depart-err' : undefined} />
						</Field>
						<Field label="Jam Kembali (WIB)" id="ch-return" error={errors.return_at}>
							<input id="ch-return" name="return_at" type="datetime-local" value={toLocalInput(chiller?.return_at)} aria-invalid={errors.return_at ? 'true' : undefined} aria-describedby={errors.return_at ? 'ch-return-err' : undefined} />
						</Field>
						<Field label="Alasan perubahan" id="ch-reason" error={errors.reason} hint={reasonHint}>
							<textarea id="ch-reason" name="reason" rows="2" aria-invalid={errors.reason ? 'true' : undefined} aria-describedby={errors.reason ? 'ch-reason-err' : undefined}></textarea>
						</Field>
					{/snippet}
				</ActionDialog>
				{#if chiller}
					<ActionDialog
						name="chiller-clear"
						label="Hapus Lampiran"
						triggerVariant="ghost"
						variant="danger"
						title="Hapus lampiran chiller?"
						description="Biaya chiller dan biaya driver di luar jam kerja pada sales order dikembalikan ke nol; total dihitung ulang oleh server."
						action="?/chillerClear"
						confirmLabel="Hapus Lampiran"
						{hidden}
					>
						{#snippet children({ errors })}
							<Field label="Alasan perubahan" id="chc-reason" error={errors.reason} hint={reasonHint}>
								<textarea id="chc-reason" name="reason" rows="2" aria-invalid={errors.reason ? 'true' : undefined} aria-describedby={errors.reason ? 'chc-reason-err' : undefined}></textarea>
							</Field>
						{/snippet}
					</ActionDialog>
				{/if}
			</div>
		{/if}
	</div>

	{#if loadError}
		<p class="banner danger" role="alert">{loadError}</p>
	{:else if !chiller}
		<p class="none">Belum ada lampiran rincian biaya mobil chiller.</p>
	{:else}
		<dl>
			<div><dt>Rute</dt><dd>{chiller.route}</dd></div>
			<div><dt>Jarak</dt><dd>{chiller.distance_km.replace('.', ',')} km</dd></div>
			<div><dt>Berangkat</dt><dd>{dateTime(chiller.depart_at)}</dd></div>
			<div><dt>Kembali</dt><dd>{dateTime(chiller.return_at)}</dd></div>
			<div><dt>Jam kerja</dt><dd>{chiller.work_start_time}–{chiller.work_end_time}</dd></div>
			<div><dt>Jam lembur</dt><dd>{chiller.overtime_hours.replace('.', ',')} jam</dd></div>
			{#if chiller.chiller_amount !== undefined}<div><dt>{EXTRA_COST_KIND.chiller}</dt><dd>{rupiah(chiller.chiller_amount)}</dd></div>{/if}
			{#if chiller.overtime_amount !== undefined}<div><dt>{EXTRA_COST_KIND.driver_overtime}</dt><dd>{rupiah(chiller.overtime_amount)}</dd></div>{/if}
			{#if chiller.rate_per_km_amount !== undefined}<div><dt>Tarif per km</dt><dd>{rupiah(chiller.rate_per_km_amount)}</dd></div>{/if}
			{#if chiller.driver_overtime_rate_per_hour_amount !== undefined}
				<div><dt>Tarif lembur per jam</dt><dd>{rupiah(chiller.driver_overtime_rate_per_hour_amount)}</dd></div>
			{/if}
			<div><dt>Diperbarui</dt><dd>{dateTime(chiller.updated_at)}</dd></div>
		</dl>
	{/if}
</Card>

<style>
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 12px;
	}
	.h {
		font: 600 16px/24px var(--font-sans);
		margin: 0;
	}
	.btns {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.none {
		margin: 0;
		color: var(--color-text-secondary);
	}
	dl {
		display: grid;
		gap: 8px;
		margin: 0;
	}
	dl div {
		display: grid;
		gap: 2px;
	}
	dt {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
		overflow-wrap: anywhere;
	}
	.banner {
		margin: 0;
	}
</style>

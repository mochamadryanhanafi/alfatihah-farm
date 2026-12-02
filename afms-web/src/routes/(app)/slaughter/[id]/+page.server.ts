import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { post, rawValues, str, validationFail } from '#lib/gudang/actions.server';
import { validateComplete, validateWeights } from '#lib/gudang/forms';
import { loadDetail, requirePermission } from '#lib/gudang/load.server';
import { sampleBatchDetail } from '#lib/gudang/sample';
import type { SlaughterBatchDetail, SlaughterItem } from '#lib/gudang/types';
import { weight } from '#lib/format/index';

export const load: PageServerLoad = async (event) => {
	const { params, parent, url } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'slaughter.view');

	const { item, sample } = await loadDetail<SlaughterBatchDetail>(event, `/v1/slaughter-batches/${encodeURIComponent(params.id)}`, {}, () =>
		sampleBatchDetail(permissions, params.id)
	);
	// Tautan keluar hanya aktif bila sesi punya izin lihat tujuannya (kontrak 04 §5.9).
	return {
		batch: item,
		sample,
		canCarcass: can(permissions, 'carcass.view'),
		// Field 💰 (jasa potong) hanya untuk pemegang finance.view — sama dengan yang dikembalikan API.
		canFee: can(permissions, 'finance.view'),
		scheduled: url.searchParams.get('scheduled') ?? '',
		received: {
			count: url.searchParams.get('received') ?? '',
			weightG: url.searchParams.get('w') ?? '',
			loc: url.searchParams.get('loc') ?? '',
			warn: url.searchParams.get('warn') ?? ''
		}
	};
};

const WEIGHT_FIELDS = ['live_weight_g', 'carcass_weight_g'] as const;

export const actions: Actions = {
	/** Isi / ubah bobot potong (POST …/record-weight). `item_version` hanya saat Edit. */
	recordWeight: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, ['item_id', 'item_version', 'live_kg', 'carcass_kg']);
		const { errors, live, carcass } = validateWeights({ live_kg: values.live_kg, carcass_kg: values.carcass_kg });
		if (Object.keys(errors).length) return validationFail(errors, values);

		const body: Record<string, unknown> = { item_id: values.item_id, live_weight_g: live, carcass_weight_g: carcass };
		if (values.item_version.trim() !== '') body.item_version = Number(values.item_version);
		const r = await post<{ item: SlaughterItem; next_item_id: string | null }>(
			event,
			`/v1/slaughter-batches/${encodeURIComponent(event.params.id)}/record-weight`,
			body,
			str(fd, 'idem'),
			values,
			['item_id', ...WEIGHT_FIELDS, 'item_version']
		);
		if (!r.ok) return r.failure;
		const it = r.res.data.item;
		return {
			flash: `${it.eartag} sudah dipotong — karkas ${weight(it.carcass_weight_g ?? 0)} tercatat di Karkas.`,
			warnings: r.warnings,
			nextItemId: r.res.data.next_item_id ?? null,
			wantNext: fd.has('next')
		};
	},

	/** Selesaikan batch (POST …/complete). */
	complete: async (event) => {
		const fd = await event.request.formData();
		const withFee = fd.has('service_fee');
		const values = rawValues(fd, ['service_fee', 'note', 'version']);
		const { errors, fee } = validateComplete({ fee: withFee ? values.service_fee : undefined, note: values.note });
		if (Object.keys(errors).length) return validationFail(errors, values);

		const body: Record<string, unknown> = { version: Number(values.version) };
		if (withFee && fee !== null) body.service_fee_per_head_amount = fee;
		if (values.note.trim()) body.note = values.note.trim();
		const r = await post<{ number?: string; slaughtered_count?: number }>(
			event,
			`/v1/slaughter-batches/${encodeURIComponent(event.params.id)}/complete`,
			body,
			str(fd, 'idem'),
			values,
			['service_fee_per_head_amount', 'note', 'version']
		);
		if (!r.ok) return r.failure;
		const d = r.res.data;
		return {
			flash: `Batch potong ${d.number ?? ''} selesai: ${d.slaughtered_count ?? ''} ekor dipotong.`.replace('  ', ' '),
			warnings: r.warnings
		};
	},

	/** Batalkan batch (POST …/cancel); alasan opsional. */
	cancel: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, ['reason', 'version']);
		if (values.reason.trim().length > 500) return validationFail({ reason: 'Catatan maksimal 500 karakter.' }, values);
		const body: Record<string, unknown> = { version: Number(values.version) };
		if (values.reason.trim()) body.reason = values.reason.trim();
		const r = await post<{ number?: string }>(event, `/v1/slaughter-batches/${encodeURIComponent(event.params.id)}/cancel`, body, str(fd, 'idem'), values, ['reason', 'version']);
		if (!r.ok) return r.failure;
		// TODO(design): teks sukses batal belum ada di kontrak/spesifikasi.
		return { flash: `Batch potong ${r.res.data.number ?? ''} dibatalkan.`.replace('  ', ' '), warnings: r.warnings };
	}
};

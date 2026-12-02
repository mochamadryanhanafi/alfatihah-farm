import { error } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { PAY_FIELDS, jakartaToday, pick, validatePay, validateReason } from '#lib/tim/forms';
import { loadOne, requireView } from '#lib/tim/load';
import { samplePayroll } from '#lib/tim/sample';
import { UUID, invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Payroll } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await requireView(event.parent, 'payroll.view');
	const id = event.params.id;
	const r = await loadOne<Payroll>(event, `/v1/payrolls/${id}`, {}, () => samplePayroll(id));
	const p = r.item;
	const has = (a: string) => Boolean(p?.allowed_actions?.includes(a));
	// GET lama belum memuat allowed_actions `edit`/`cancel` (07 §6.17.3): digerbang izin + status; server tetap menolak.
	const canEdit = has('edit') || (Boolean(p) && p!.status === 'draft' && can(permissions, 'payroll.manage'));
	const canCancel = has('cancel') || (Boolean(p) && ['draft', 'approved', 'paid'].includes(p!.status) && can(permissions, 'payroll.void'));
	return { payroll: p, sample: r.sample, loadError: r.loadError, canApprove: has('approve'), canPay: has('pay'), canEdit, canCancel, today: jakartaToday() };
};

const need = (id: string) => {
	if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
};

export const actions: Actions = {
	approve: async (event) => {
		need(event.params.id);
		const fd = await event.request.formData();
		const r = await write<Payroll>(event, { path: `/v1/payrolls/${event.params.id}/approve`, method: 'POST', body: { version: Number(fd.get('version')) }, known: [], values: {}, action: 'approve' });
		if (!r.ok) return r.failure;
		return { ok: true, action: 'approve', message: 'Slip gaji disetujui.' };
	},
	pay: async (event) => {
		need(event.params.id);
		const fd = await event.request.formData();
		const values = pick(fd, PAY_FIELDS);
		const errors = validatePay(values, jakartaToday());
		if (Object.keys(errors).length) return invalid(values, errors, 'pay');
		const r = await write<Payroll>(event, {
			path: `/v1/payrolls/${event.params.id}/pay`,
			method: 'POST',
			body: { version: Number(fd.get('version')), payment_method: values.payment_method, paid_date: values.paid_date },
			known: PAY_FIELDS,
			values,
			action: 'pay'
		});
		if (!r.ok) return r.failure;
		return { ok: true, action: 'pay', message: 'Pembayaran gaji dicatat. Biaya Gaji ABK diposting oleh server.' };
	},
	cancel: async (event) => {
		need(event.params.id);
		const fd = await event.request.formData();
		const reason = String(fd.get('reason') ?? '');
		const msg = validateReason(reason);
		if (msg) return invalid({ reason }, { reason: msg }, 'cancel');
		const r = await write<Payroll>(event, {
			path: `/v1/payrolls/${event.params.id}/cancel`,
			method: 'POST',
			body: { reason: reason.trim(), version: Number(fd.get('version')) },
			known: ['reason'],
			values: { reason },
			action: 'cancel'
		});
		if (!r.ok) return r.failure;
		return { ok: true, action: 'cancel', message: 'Slip gaji dibatalkan.' };
	}
};

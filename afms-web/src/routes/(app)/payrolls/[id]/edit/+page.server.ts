import { error, redirect } from '@sveltejs/kit';
import { PAYROLL_UPDATE_FIELDS, pick, payrollUpdateBody, validatePayrollUpdate } from '#lib/tim/forms';
import { loadOne, requireView } from '#lib/tim/load';
import { UUID, invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Payroll } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	await requireView(event.parent, 'payroll.manage');
	const id = event.params.id;
	const r = await loadOne<Payroll>(event, `/v1/payrolls/${id}`, {}, () => null);
	const p = r.item;
	if (!p) error(404, r.loadError ?? 'Data tidak ditemukan.', { code: 'not_found' });
	// Bukan draft: tampilkan catatan (bukan halaman galat) agar banner galat server (409) tetap terbaca setelah aksi gagal.
	const locked = p.status !== 'draft';
	const n = (x: number | undefined) => (x === undefined ? '' : String(x));
	const values: Record<string, string> = {
		base_salary_amount: n(p.base_salary_amount),
		incentive_amount: n(p.incentive_amount),
		overtime_amount: n(p.overtime_amount),
		performance_bonus_amount: n(p.performance_bonus_amount),
		deduction_amount: n(p.deduction_amount),
		note: ''
	};
	return { id, employeeName: p.employee.name, month: p.month, version: p.version ?? 0, values, locked };
};

export const actions: Actions = {
	default: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, PAYROLL_UPDATE_FIELDS);
		const errors = validatePayrollUpdate(values);
		if (Object.keys(errors).length) return invalid(values, errors);
		// PATCH tidak idempoten (07 §6.17.2): kirim ulang versi sama → 409 stale_version.
		const r = await write<Payroll>(event, { path: `/v1/payrolls/${id}`, method: 'PATCH', body: payrollUpdateBody(values, Number(fd.get('version'))), known: PAYROLL_UPDATE_FIELDS, values });
		if (!r.ok) return r.failure;
		redirect(303, `/payrolls/${id}?diubah=1`);
	}
};

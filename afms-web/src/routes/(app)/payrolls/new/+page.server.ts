import { jakartaToday, PAYROLL_CREATE_FIELDS, payrollCreateBody, pick, validatePayrollCreate } from '#lib/tim/forms';
import { requireView } from '#lib/tim/load';
import { loadEmployeeLookup } from '#lib/tim/lookups.server';
import { invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';

interface Created {
	id: string;
	employee: { id: string; name: string };
	month: string;
	status: string;
}
interface Result {
	created: Created[];
	skipped: { employee: { id: string; name: string }; reason: string }[];
}

export const load: PageServerLoad = async (event) => {
	// Buat slip = payroll.manage (07 §6.17.1). payroll.view saja → 403.
	await requireView(event.parent, 'payroll.manage');
	const emp = await loadEmployeeLookup(event, true);
	return { employees: emp.employees, lookupFailed: emp.lookupFailed, thisMonth: jakartaToday().slice(0, 7), idemAll: crypto.randomUUID(), idemSingle: crypto.randomUUID() };
};

function handler(mode: 'all_active' | 'single') {
	return async (event: Parameters<Actions[string]>[0]) => {
		const fd = await event.request.formData();
		const values = { ...pick(fd, PAYROLL_CREATE_FIELDS), mode };
		const errors = validatePayrollCreate(values, jakartaToday().slice(0, 7));
		if (Object.keys(errors).length) return invalid(values, errors, mode);
		const r = await write<Result>(event, {
			path: '/v1/payrolls',
			method: 'POST',
			body: payrollCreateBody(values),
			known: PAYROLL_CREATE_FIELDS,
			values,
			action: mode,
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		const created = r.data.created ?? [];
		const skipped = r.data.skipped ?? [];
		return { ok: true, action: mode, values, created, skipped, message: `${created.length} slip gaji dibuat, ${skipped.length} dilewati.` };
	};
}

export const actions: Actions = { all_active: handler('all_active'), single: handler('single') };

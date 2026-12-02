import { can } from '#lib/auth/can';
import { pickQuery } from '#lib/server/list';
import { loadList, requireView } from '#lib/tim/load';
import { samplePayrolls } from '#lib/tim/sample';
import type { PageServerLoad } from './$types';
import type { Payroll, PayrollSummary } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	// ABK dan peran tanpa payroll.view → 403; tidak ada lingkup-diri di modul gaji (kontrak §5.9).
	const { permissions } = await requireView(event.parent, 'payroll.view');
	const query = pickQuery(event.url, ['month', 'status', 'employee_id', 'cursor']);
	const res = await loadList<Payroll, PayrollSummary>(event, '/v1/payrolls', query, () => samplePayrolls(query));
	return { ...res, query, filtered: Boolean(query.status || query.employee_id), canCreate: can(permissions, 'payroll.manage') };
};

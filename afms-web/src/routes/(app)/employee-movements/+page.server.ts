import { can } from '#lib/auth/can';
import { pickQuery } from '#lib/server/list';
import { loadList, requireView } from '#lib/tim/load';
import { sampleTransfers } from '#lib/tim/sample';
import type { PageServerLoad } from './$types';
import type { StaffTransfer, TransferSummary } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await requireView(event.parent, 'employee.view');
	const query = pickQuery(event.url, ['q', 'employee_id', 'cursor']);
	const res = await loadList<StaffTransfer, TransferSummary>(event, '/v1/employee-transfers', query, () => sampleTransfers(query));
	return { ...res, canManage: can(permissions, 'employee.manage'), query, filtered: Boolean(query.q || query.employee_id) };
};

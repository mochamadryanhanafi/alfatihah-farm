import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { pickQuery } from '#lib/server/list';
import { loadList, requireView } from '#lib/tim/load';
import { sampleEmployees } from '#lib/tim/sample';
import type { Employee, EmployeeSummary } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await requireView(event.parent, 'employee.view');
	const query = pickQuery(event.url, ['q', 'status', 'cursor']);
	const res = await loadList<Employee, EmployeeSummary>(event, '/v1/employees', query, () => sampleEmployees(query));
	return { ...res, query, filtered: Boolean(query.q || query.status), canManage: can(permissions, 'employee.manage') };
};

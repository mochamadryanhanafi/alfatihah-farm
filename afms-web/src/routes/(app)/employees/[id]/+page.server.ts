import { can } from '#lib/auth/can';
import { manualLink } from '#lib/pengaturan/invitation';
import { pickQuery } from '#lib/server/list';
import { loadList, loadOne, requireView } from '#lib/tim/load';
import { loadRoleOptions } from '#lib/tim/lookups.server';
import { INVITE_FIELDS, SALARY_FIELDS, inviteBody, pick, salaryBody, validateInvite, validateSalary } from '#lib/tim/forms';
import { UUID, invalid, write } from '#lib/tim/write.server';
import { error } from '@sveltejs/kit';
import { sampleEmployee, samplePayrolls, sampleTasks, sampleTransfers } from '#lib/tim/sample';
import type { Actions, PageServerLoad } from './$types';
import type { Employee, Payroll, PayrollSummary, StaffTransfer, Task, TaskSummary, TransferSummary } from '#lib/tim/types';

// Tab "Aktivitas" tidak ada: kontrak 06 tidak punya endpoint riwayat aktivitas ABK.
const TABS = ['ringkasan', 'perpindahan', 'tugas', 'gaji'] as const;
type Tab = (typeof TABS)[number];

export const load: PageServerLoad = async (event) => {
	const { viewer, permissions } = await requireView(event.parent, 'employee.view');
	const id = event.params.id;
	const showPayroll = can(permissions, 'payroll.view');
	const showTasks = can(permissions, 'task.view');
	const raw = event.url.searchParams.get('tab');
	const tab: Tab = TABS.includes(raw as Tab) && (raw !== 'gaji' || showPayroll) && (raw !== 'tugas' || showTasks) ? (raw as Tab) : 'ringkasan';

	const emp = await loadOne<Employee>(event, `/v1/employees/${id}`, {}, () => sampleEmployee(id, viewer));
	const cursor = pickQuery(event.url, ['cursor']);

	let transfers = null;
	let tasks = null;
	let payrolls = null;
	if (emp.item) {
		if (tab === 'perpindahan') {
			const q = { employee_id: id, ...cursor };
			transfers = await loadList<StaffTransfer, TransferSummary>(event, '/v1/employee-transfers', q, () => sampleTransfers(q));
		} else if (tab === 'tugas') {
			const q = { employee_id: id, period: 'this_month', status_group: 'all', ...cursor };
			tasks = await loadList<Task, TaskSummary>(event, '/v1/tasks', q, () => sampleTasks(q, viewer));
		} else if (tab === 'gaji') {
			const q = { employee_id: id, ...cursor };
			payrolls = await loadList<Payroll, PayrollSummary>(event, '/v1/payrolls', q, () => samplePayrolls(q));
		}
	}
	const item = emp.item;
	// GET lama belum memuat allowed_actions `invite`/`edit_salary` (07 §7): tombol digerbang izin + status.
	const canManage = Boolean(item?.allowed_actions?.includes('edit')) || (!item?.allowed_actions && can(permissions, 'employee.manage'));
	const canInvite = Boolean(item) && item!.status === 'active' && !item!.has_login_account && can(permissions, 'user.manage') && can(permissions, 'employee.manage');
	const canSalary = Boolean(item) && can(permissions, 'payroll.manage');
	const roles = canInvite ? await loadRoleOptions(event) : null;
	return {
		canManage,
		canInvite,
		canSalary,
		roles,
		employee: emp.item,
		sample: emp.sample,
		loadError: emp.loadError,
		tab,
		showPayroll,
		showTasks,
		canViewPerformance: can(permissions, 'performance.view'),
		transfers,
		tasks,
		payrolls
	};
};

const SAL_KNOWN = [...SALARY_FIELDS] as const;

export const actions: Actions = {
	// Gaji pokok ABK (💰): PUT, tidak idempoten — kirim ulang versi sama = 409 stale_version (muat ulang).
	salary: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, SALARY_FIELDS);
		const errors = validateSalary(values);
		if (Object.keys(errors).length) return invalid(values, errors, 'salary');
		const r = await write<Employee>(event, { path: `/v1/employees/${id}/salary`, method: 'PUT', body: salaryBody(values, Number(fd.get('version'))), known: SAL_KNOWN, values, action: 'salary' });
		if (!r.ok) return r.failure;
		return { ok: true, action: 'salary', message: 'Gaji pokok disimpan. Hanya memengaruhi slip yang dibuat sesudahnya.' };
	},
	invite: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, INVITE_FIELDS);
		const errors = validateInvite(values);
		if (Object.keys(errors).length) return invalid(values, errors, 'invite');
		const r = await write<unknown>(event, {
			path: `/v1/employees/${id}/invitation`,
			method: 'POST',
			body: inviteBody(values),
			known: INVITE_FIELDS,
			values,
			action: 'invite',
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		const link = manualLink(r.extra?.invitation);
		return { ok: true, action: 'invite', message: link.setupUrl ? 'Akun dibuat.' : 'Undangan dikirim. ABK menerima tautan untuk mengatur kata sandi.', ...link };
	},
	status: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const next = String(fd.get('status') ?? '');
		if (next !== 'active' && next !== 'inactive') return invalid({ status: next }, { status: 'Status tidak valid.' }, 'status');
		const r = await write<Employee>(event, {
			path: `/v1/employees/${id}`,
			method: 'PATCH',
			body: { version: Number(fd.get('version')), status: next },
			known: ['status'],
			values: { status: next },
			action: 'status'
		});
		if (!r.ok) return r.failure;
		return { ok: true, action: 'status', message: next === 'inactive' ? 'ABK dinonaktifkan.' : 'ABK diaktifkan.' };
	}
};

import { error } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isMissing, isNotImplemented } from '#lib/server/list';
import { apiFail, requirePermission } from '#lib/kesehatan/actions';
import { sampleHealthDetail } from '#lib/kesehatan/sample';
import type { HealthRecord } from '#lib/kesehatan/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'health.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}
	const r = await api<HealthRecord>(event, `/v1/health-records/${encodeURIComponent(params.id)}`);

	let record: HealthRecord | null = null;
	let sample = false;
	if (r.ok) record = r.data;
	else if (isNotImplemented(r) || (isMissing(r) && sampleHealthDetail(params.id))) {
		sample = true;
		record = sampleHealthDetail(params.id);
		if (!record) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	} else if (r.error.status === 404) error(404, r.error.message, { code: 'not_found' });
	else if (r.error.status === 403) error(403, r.error.message, { code: 'forbidden' });
	else error(r.error.status || 503, r.error.message, { code: r.error.code });

	const canManage = can(permissions, 'health.manage');
	return {
		record: { ...record, allowed_actions: canManage ? (record.allowed_actions ?? []) : [] },
		sample
	};
};

export const actions: Actions = {
	/** POST /v1/health-records/{id}/mark-recovered — tanpa body. */
	recover: async (event) => {
		await requirePermission(event, 'health.manage');
		const r = await api<HealthRecord>(event, `/v1/health-records/${encodeURIComponent(event.params.id)}/mark-recovered`, { method: 'POST', body: {} });
		if (!r.ok) return apiFail('recover', r, {});
		// Teks dari kontrak §5.18.
		return { form: 'recover', success: true as const, message: 'Kondisi ternak kembali Sehat dan karantina yang terkait diakhiri.' };
	}
};

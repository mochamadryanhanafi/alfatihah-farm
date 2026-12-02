import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleNumbering } from '#lib/pengaturan/sample';
import type { NumberingSettings } from '#lib/pengaturan/types';
import { parseNumbering, toValues } from '#lib/pengaturan/validate';
import { NUMBERING_DOC_ORDER } from '#lib/pengaturan/labels';
import type { Actions, PageServerLoad } from './$types';

const KNOWN = ['style', 'formal_fixed_code', ...NUMBERING_DOC_ORDER.map((d) => `prefixes.${d}`)];

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'settings.view');
	const r = await loadApi<NumberingSettings>(event, '/v1/settings/numbering', sampleNumbering);
	return { settings: r.data, sample: r.sample, loadError: r.loadError, canManage: can(permissions, 'settings.manage') };
};

export const actions: Actions = {
	default: async (event) => {
		const values = toValues(await event.request.formData());
		const { errors, body } = parseNumbering(values);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, '/v1/settings/numbering', { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, KNOWN);
		return { saved: true };
	}
};

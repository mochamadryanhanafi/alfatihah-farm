import { can } from '#lib/auth/can';
import { isChosenFile, uploadFile } from '#lib/impor/upload.server';
import { api } from '#lib/server/api';
import { failApi, failForm, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleGeneral } from '#lib/pengaturan/sample';
import type { GeneralSettings } from '#lib/pengaturan/types';
import { parseGeneral, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

const KNOWN = [
	'company.logo_file', 'company.name', 'company.tagline', 'company.address', 'company.phone', 'company.email', 'company.payment_info',
	'operations.animal_id_prefix', 'operations.weight_change_threshold_percent', 'operations.max_weight_kg',
	'operations.pen_utilization_warning_percent', 'operations.default_block_capacity', 'operations.near_expiry_days',
	'operations.mortality_default_price_per_kg_amount'
];

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'settings.view');
	const r = await loadApi<GeneralSettings>(event, '/v1/settings/general', sampleGeneral);
	// 💰 hanya dirender bila field-nya ada di respons (tidak pernah "Rp 0"/kosong pengganti "tak berizin").
	const hasMortalityPrice = Boolean(r.data && r.data.operations.mortality_default_price_per_kg_amount !== undefined);
	return { settings: r.data, sample: r.sample, loadError: r.loadError, canManage: can(permissions, 'settings.manage'), hasMortalityPrice };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = toValues(fd);
		const { errors, body } = parseGeneral(values, values.has_mortality_price === '1');
		// TODO(design): teks banner validasi tidak ada di DESIGN.md.
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values);

		// Logo baru: unggah dulu (purpose=company_logo), lalu rujuk id-nya di PATCH. Penolakan API disampaikan apa adanya.
		const logo = fd.get('company.logo_file');
		if (isChosenFile(logo)) {
			const up = await uploadFile(event, logo, 'company_logo');
			if (!up.ok) {
				const msg = [up.error.message, ...up.error.fields.map((f) => f.message)].filter((m, i, a) => m && a.indexOf(m) === i).join(' ');
				return failForm(up.error.status >= 400 && up.error.status <= 599 ? up.error.status : 503, { errors: { 'company.logo_file': up.error.fields[0]?.message ?? up.error.message }, formError: msg }, values);
			}
			(body.company as Record<string, unknown>).logo_upload_id = up.data.id;
		}
		const r = await api(event, '/v1/settings/general', { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, KNOWN);
		return { saved: true };
	}
};

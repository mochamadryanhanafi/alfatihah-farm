import { can } from '#lib/auth/can';
import { isChosenFile, uploadFile } from '#lib/impor/upload.server';
import { api } from '#lib/server/api';
import { failApi, failForm, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleTemplates } from '#lib/pengaturan/sample';
import type { DocumentTemplates } from '#lib/pengaturan/types';
import { parseTemplates, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

const KNOWN = [
	'bank.name', 'bank.account_number', 'bank.account_holder', 'signatory.name', 'signatory.title', 'default_tax_percent',
	'invoice_footer', 'receipt.instagram', 'receipt.admin_phone', 'receipt.note', 'receipt.receiver.name', 'receipt.receiver.title',
	'receipt.approver.name', 'receipt.approver.title', 'chiller.rate_per_km_amount', 'chiller.driver_overtime_rate_per_hour_amount',
	'chiller.work_start_time', 'chiller.work_end_time'
];

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'settings.view');
	const r = await loadApi<DocumentTemplates>(event, '/v1/settings/document-templates', () => sampleTemplates(permissions));
	// 💰 hanya dirender bila field-nya ada di respons (tidak pernah "Rp 0" pengganti).
	const hasChiller = Boolean(r.data && r.data.chiller.rate_per_km_amount !== undefined);
	return { settings: r.data, sample: r.sample, loadError: r.loadError, canManage: can(permissions, 'settings.manage'), hasChiller };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = toValues(fd);
		const { errors, body } = parseTemplates(values, values.has_chiller === '1');
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)

		// Tanda tangan baru: unggah dulu (purpose=signature), lalu rujuk id-nya di PATCH. Penolakan API disampaikan apa adanya.
		for (const who of ['receiver', 'approver'] as const) {
			const fieldName = `receipt.${who}.signature_file`;
			const f = fd.get(fieldName);
			if (!isChosenFile(f)) continue;
			const up = await uploadFile(event, f, 'signature');
			if (!up.ok) {
				const msg = [up.error.message, ...up.error.fields.map((x) => x.message)].filter((m, i, a) => m && a.indexOf(m) === i).join(' ');
				return failForm(up.error.status >= 400 && up.error.status <= 599 ? up.error.status : 503, { errors: { [fieldName]: up.error.fields[0]?.message ?? up.error.message }, formError: msg }, values);
			}
			((body.receipt as Record<string, Record<string, unknown>>)[who]).signature_upload_id = up.data.id;
		}
		const r = await api(event, '/v1/settings/document-templates', { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, KNOWN);
		return { saved: true };
	}
};

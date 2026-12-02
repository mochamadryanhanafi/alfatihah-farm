import { redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { TRANSFER_FIELDS, readTransfer, transferBody, validateTransfer } from '#lib/dokumen/transfer';
import { requireView } from '#lib/tim/load';
import { loadPlacementLookups } from '#lib/tim/lookups.server';
import type { Placement, StaffTransfer } from '#lib/tim/types';
import { invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';

interface EmployeeOption {
	id: string;
	label: string;
	sublabel?: string | null;
	disabled?: boolean;
	/** Kontrak 06 §5.11 menyebut `extra.placement`; API nyata mengirim `placement` langsung — dibaca keduanya. */
	placement?: Placement | null;
	extra?: { placement?: Placement | null } | null;
}

// Izin employee.manage (kontrak 06 §5.7). Daftar ABK: GET /v1/lookups/employees (aktif saja); penempatan saat ini
// dibaca dari `extra.placement` untuk panel "Asal" (asal sebenarnya diambil server saat disimpan).
export const load: PageServerLoad = async (event) => {
	await requireView(event.parent, 'employee.manage');
	const [emps, place] = await Promise.all([api<EmployeeOption[]>(event, '/v1/lookups/employees', { query: { limit: 100 } }), loadPlacementLookups(event, false)]);
	const values = Object.fromEntries(TRANSFER_FIELDS.map((f) => [f, ''])) as Record<string, string>;
	values.employee_id = event.url.searchParams.get('employee_id') ?? '';
	return {
		values,
		employees: emps.ok ? emps.data : [],
		pens: place.pens,
		blocks: place.blocks,
		lookupFailed: !emps.ok || place.lookupFailed,
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = readTransfer(fd);
		const errors = validateTransfer(values);
		if (Object.keys(errors).length) return invalid(values, errors as Record<string, string>);
		const r = await write<StaffTransfer>(event, {
			path: '/v1/employee-transfers',
			method: 'POST',
			body: transferBody(values),
			known: TRANSFER_FIELDS,
			values,
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		redirect(303, '/employee-movements?dicatat=1');
	}
};

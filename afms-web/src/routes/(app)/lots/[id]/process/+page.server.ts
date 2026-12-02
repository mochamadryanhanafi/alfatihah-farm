import { error, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { lookup, post, rawValues, requireManage, str, validationFail } from '#lib/gudang/actions.server';
import { emptyOutput, filledOutputs, jakartaToday, MAX_OUTPUTS, parseKgToGrams, parseQty, validateProcess, type OutputRow } from '#lib/gudang/forms';
import { loadDetail } from '#lib/gudang/load.server';
import type { ProcessResult, ProductStockDetail } from '#lib/gudang/types';

// AFMS-413 Proses Produk (kontrak 04 §5.19). Bahan = stok `{id}`; hanya bila server mengizinkan `process`.
export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requireManage(permissions, 'inventory.manage');

	const { item } = await loadDetail<ProductStockDetail>(event, `/v1/product-stocks/${encodeURIComponent(params.id)}`, {}, () => null);
	if (!item.allowed_actions.includes('process')) error(409, 'Stok ini tidak dapat diproses.', { code: 'state_conflict' });
	const [productTypes, locations] = await Promise.all([lookup(event, '/v1/lookups/product-types'), lookup(event, '/v1/lookups/storage-locations')]);
	return { stock: item, productTypes, locations, today: jakartaToday(), idem: crypto.randomUUID() };
};

function readOutputs(fd: FormData): OutputRow[] {
	const rows: OutputRow[] = [];
	for (let i = 0; i < MAX_OUTPUTS; i++) {
		if (!fd.has(`outputs.${i}.product_type_id`) && !fd.has(`outputs.${i}.qty`) && !fd.has(`outputs.${i}.weight_kg`)) {
			if (i > 0) break;
			rows.push(emptyOutput());
			break;
		}
		rows.push({
			product_type_id: String(fd.get(`outputs.${i}.product_type_id`) ?? ''),
			qty: String(fd.get(`outputs.${i}.qty`) ?? ''),
			weight_kg: String(fd.get(`outputs.${i}.weight_kg`) ?? ''),
			location_id: String(fd.get(`outputs.${i}.location_id`) ?? '')
		});
	}
	return rows;
}

function echoOutputs(rows: OutputRow[]): Record<string, string> {
	const out: Record<string, string> = { output_count: String(rows.length) };
	rows.forEach((r, i) => {
		out[`outputs.${i}.product_type_id`] = r.product_type_id;
		out[`outputs.${i}.qty`] = r.qty;
		out[`outputs.${i}.weight_kg`] = r.weight_kg;
		out[`outputs.${i}.location_id`] = r.location_id;
	});
	return out;
}

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const id = event.params.id;
		const values = rawValues(fd, ['processed_on', 'input_kg', 'note', 'received_on', 'stock_weight_g']);
		const rows = readOutputs(fd);
		const echo = { ...values, ...echoOutputs(rows) };
		const stockW = Number(values.stock_weight_g);
		const { errors, inputG } = validateProcess(
			{ processed_on: values.processed_on, input_kg: values.input_kg, note: values.note, outputs: rows },
			/^\d{4}-\d{2}-\d{2}$/.test(values.received_on) ? values.received_on : '0000-00-00',
			Number.isFinite(stockW) && stockW > 0 ? stockW : Number.MAX_SAFE_INTEGER,
			jakartaToday()
		);
		if (Object.keys(errors).length) return validationFail(errors, echo);

		const outputs = filledOutputs(rows).map(({ row }) => ({
			product_type_id: row.product_type_id,
			qty: parseQty(row.qty),
			weight_g: parseKgToGrams(row.weight_kg),
			location_id: row.location_id.trim() || null
		}));
		const body: Record<string, unknown> = { processed_on: values.processed_on, input_weight_g: inputG, outputs };
		if (values.note.trim()) body.note = values.note.trim();

		// Peta galat `outputs.N.*` diindeks terhadap baris yang DIKIRIM; sesuaikan ke indeks form.
		const sent = filledOutputs(rows).map((x) => x.index);
		const r = await post<ProcessResult>(event, `/v1/product-stocks/${encodeURIComponent(id)}/process`, body, str(fd, 'idem'), echo, ['processed_on', 'input_weight_g', 'note', 'outputs']);
		if (!r.ok) {
			const data = (r.failure as { data?: { fields?: { field: string; message: string }[] } }).data;
			if (data?.fields) {
				data.fields = data.fields.map((f) => {
					const m = /^outputs\.(\d+)\.(.+)$/.exec(f.field);
					return m ? { ...f, field: `outputs.${sent[Number(m[1])] ?? m[1]}.${m[2]}` } : f;
				});
			}
			return r.failure;
		}
		const d = r.res.data;
		const q = new URLSearchParams({ flash: 'processed', in: String(d.input_weight_g), out: String(d.output_weight_g), y: String(d.yield_percent) });
		if (r.warnings[0]) q.set('warn', r.warnings[0]);
		redirect(303, `/lots/${encodeURIComponent(id)}?${q.toString()}`);
	}
};

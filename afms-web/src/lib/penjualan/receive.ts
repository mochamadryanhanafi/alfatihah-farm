// Penyusun badan `POST /v1/shipments/{id}/receive` dari isian form (kontrak §5.8). Murni (dapat diuji).
// Hanya memvalidasi kelengkapan/format dasar dengan pesan persis kontrak; aturan bisnis (waktu, selisih) tetap di server.

export interface FieldError {
	field: string;
	message: string;
}

export type ReceiveBuild = { ok: true; body: Record<string, unknown> } | { ok: false; errors: FieldError[] };

/** "38,5" / "38.5" / "38" → gram (38500). Kosong atau bukan angka → null. Negatif tetap angka (ditolak pemanggil). */
export function parseKg(text: string | null | undefined): number | null {
	const t = (text ?? '').trim().replace(/\s/g, '').replace(',', '.');
	if (t === '' || !/^-?\d+(\.\d+)?$/.test(t)) return null;
	return Math.round(Number(t) * 1000);
}

/** Qty desimal ≥ 0 sebagai string; kosong/invalid → null. */
export function parseQty(text: string | null | undefined): string | null {
	const t = (text ?? '').trim().replace(',', '.');
	if (t === '' || !/^-?\d+(\.\d+)?$/.test(t)) return null;
	return String(Number(t));
}

/** `datetime-local` (waktu Jakarta) → ISO 8601 dengan offset +07:00. */
export function jakartaIso(local: string): string {
	return local.length === 16 ? `${local}:00+07:00` : `${local}+07:00`;
}

export function buildReceiveBody(f: Record<string, string>, itemIds: readonly string[]): ReceiveBuild {
	const errors: FieldError[] = [];
	const recipient = (f.recipient_name ?? '').trim();
	if (!recipient || recipient.length > 80) errors.push({ field: 'recipient_name', message: 'Nama penerima wajib diisi.' });

	const mode = f.mode === 'total_only' ? 'total_only' : 'per_item';
	const body: Record<string, unknown> = { recipient_name: recipient, mode };
	if (f.received_at) body.received_at = jakartaIso(f.received_at);
	const note = (f.note ?? '').trim();
	if (note) body.note = note;

	if (mode === 'per_item') {
		const items = itemIds.map((id, i) => {
			const qty = parseQty(f[`qty_${id}`]);
			const g = parseKg(f[`kg_${id}`]);
			if (qty === null || Number(qty) < 0) errors.push({ field: `items.${i}.received_qty`, message: 'Qty diterima tidak boleh kurang dari 0.' });
			if (g === null || g < 0) errors.push({ field: `items.${i}.received_weight_g`, message: 'Bobot diterima tidak boleh kurang dari 0.' });
			return { item_id: id, received_qty: qty ?? '0', received_weight_g: g ?? 0 };
		});
		body.items = items;
	} else {
		const qty = parseQty(f.total_qty);
		const g = parseKg(f.total_kg);
		if (qty === null || Number(qty) < 0) errors.push({ field: 'total_received_qty', message: 'Total qty diterima wajib diisi.' });
		if (g === null || g < 0) errors.push({ field: 'total_received_weight_g', message: 'Total bobot diterima wajib diisi.' });
		body.total_received_qty = qty ?? '0';
		body.total_received_weight_g = g ?? 0;
	}
	return errors.length ? { ok: false, errors } : { ok: true, body };
}

// Penerimaan & penyelesaian mutasi (kontrak 07 §6.16). Helper murni.
import { ISO_DATE, jakartaToday, type FormErrors } from './formkit';

/** Eartag dari teks tempel (dipisah spasi/koma/titik koma/baris), huruf besar, tanpa duplikat. */
export function parseEartags(text: string): string[] {
	const out: string[] = [];
	for (const part of text.split(/[\s,;]+/)) {
		const t = part.trim().toUpperCase();
		if (t && !out.includes(t)) out.push(t);
	}
	return out;
}

export interface ReceiveValues {
	livestock_ids: string[];
	eartags: string;
	received_date: string;
	note: string;
}

export function validateReceive(v: ReceiveValues, transferDate: string, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	if (v.livestock_ids.length === 0 && parseEartags(v.eartags).length === 0) e.livestock_ids = 'Pilih atau scan minimal satu ternak.';
	const d = v.received_date.trim();
	if (d !== '') {
		if (!ISO_DATE.test(d)) e.received_date = 'Tanggal terima tidak boleh sebelum tanggal mutasi.'; // TODO(design): format tanggal tak sah
		else if (d < transferDate) e.received_date = 'Tanggal terima tidak boleh sebelum tanggal mutasi.';
		else if (d > today) e.received_date = 'Tanggal terima tidak boleh melewati hari ini.'; // TODO(design): kontrak menyebut ≤ hari ini tanpa teks
	}
	if (v.note.trim().length > 255) e.note = 'Catatan terlalu panjang.';
	return e;
}

export function receiveBody(v: ReceiveValues): Record<string, unknown> {
	const tags = parseEartags(v.eartags);
	return {
		...(v.livestock_ids.length ? { livestock_ids: v.livestock_ids } : {}),
		...(tags.length ? { eartags: tags } : {}),
		...(v.received_date.trim() ? { received_date: v.received_date.trim() } : {}),
		note: v.note.trim() === '' ? null : v.note.trim()
	};
}

export function validateComplete(note: string): FormErrors {
	return note.trim().length > 500 ? { note: 'Catatan terlalu panjang.' } : {};
}

/** Tahap stepper dari status: sent → Dikirim, received → Diterima, completed/recorded → semua selesai. */
export function transferStepIndex(status: string): number {
	return status === 'sent' ? 1 : status === 'received' ? 2 : status === 'completed' || status === 'recorded' ? 4 : 0;
}

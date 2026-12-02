// Badan permintaan aksi tulis mitra (kontrak, klaim, settlement) dari isian formulir.
// Pesan galat lokal hanya yang tertulis persis di kontrak 07 §6.14; sisanya ditegakkan API.
import { checkReason, nullIfBlank, parseSignedAmount } from './act';

export interface Built {
	body: Record<string, unknown>;
	errors: Record<string, string>;
}

export const MSG = {
	ratioSum: 'Rasio bagi hasil harus berjumlah 100.',
	claimAmount: 'Nominal wajib diisi dan lebih dari 0.',
	payAmount: 'Nominal wajib diisi dan lebih dari 0.'
} as const;

type Get = (key: string) => string;

/** `{first, second}` dari dua isian; `null` bila keduanya kosong. Isian tak valid → galat `share_ratio`. */
export function buildRatio(get: Get, errors: Record<string, string>): { first: number; second: number } | null {
	const f = get('ratio_first').trim();
	const s = get('ratio_second').trim();
	if (!f && !s) return null;
	if (!/^\d+$/.test(f) || !/^\d+$/.test(s) || Number(f) + Number(s) !== 100) {
		errors.share_ratio = MSG.ratioSum;
		return null;
	}
	return { first: Number(f), second: Number(s) };
}

export function buildContractCreate(get: Get, all: (k: string) => string[], requireRatio: boolean): Built {
	const errors: Record<string, string> = {};
	const ratio = buildRatio(get, errors);
	if (requireRatio && !ratio && !errors.share_ratio) errors.share_ratio = MSG.ratioSum;
	const ids = all('livestock_ids');
	return {
		errors,
		body: {
			start_date: get('start_date').trim() || undefined,
			end_date: get('end_date').trim() || undefined,
			...(requireRatio && ratio ? { share_ratio: ratio } : {}),
			...(ids.length ? { livestock_ids: ids } : {}),
			note: nullIfBlank(get('note'))
		}
	};
}

export function buildContractUpdate(get: Get, all: (k: string) => string[], profitSharing: boolean): Built {
	const errors: Record<string, string> = {};
	const body: Record<string, unknown> = {};
	const end = get('end_date').trim();
	if (end && end !== get('orig_end_date')) body.end_date = end;
	if (get('note') !== get('orig_note')) body.note = nullIfBlank(get('note'));
	if (profitSharing) {
		const ratio = buildRatio(get, errors);
		const origKey = `${get('orig_ratio_first')}:${get('orig_ratio_second')}`;
		if (ratio && `${ratio.first}:${ratio.second}` !== origKey) body.share_ratio = ratio;
	}
	const add = all('add_livestock_ids');
	if (add.length) body.add_livestock_ids = add;
	return { errors, body };
}

export function buildClaim(get: Get): Built {
	const errors: Record<string, string> = {};
	const amount = parseSignedAmount(get('amount'));
	if (amount === null || amount <= 0) errors.amount = MSG.claimAmount;
	return {
		errors,
		body: {
			kind: get('kind') || undefined,
			direction: get('direction') || undefined,
			amount: amount ?? undefined,
			date: get('date').trim() || undefined,
			description: get('description').trim() || undefined,
			livestock_id: nullIfBlank(get('livestock_id')),
			contract_id: nullIfBlank(get('contract_id'))
		}
	};
}

/** Baris manual settlement dari isian berulang `ml_desc[]`/`ml_amount[]`. Baris kosong total dilewati. */
export function buildManualLines(descs: string[], amounts: string[]): { description: string; amount: number }[] {
	const out: { description: string; amount: number }[] = [];
	for (let i = 0; i < Math.max(descs.length, amounts.length); i++) {
		const d = (descs[i] ?? '').trim();
		const a = (amounts[i] ?? '').trim();
		if (!d && !a) continue;
		// Nominal tak terbaca dikirim 0 agar API menjawab dengan pesan validasinya sendiri (amount ≠ 0).
		out.push({ description: d, amount: parseSignedAmount(a) ?? 0 });
	}
	return out;
}

export function buildSettlement(get: Get, all: (k: string) => string[], withNote: boolean): Built {
	const manual = buildManualLines(all('ml_desc'), all('ml_amount'));
	return {
		errors: {},
		body: {
			contract_id: get('contract_id') || undefined,
			period_from: get('period_from').trim() || undefined,
			period_to: get('period_to').trim() || undefined,
			...(manual.length ? { manual_lines: manual } : {}),
			...(withNote ? { note: nullIfBlank(get('note')) } : {})
		}
	};
}

export function buildPay(get: Get): Built {
	const errors: Record<string, string> = {};
	const amount = parseSignedAmount(get('amount'));
	if (amount === null || amount <= 0) errors.amount = MSG.payAmount;
	return {
		errors,
		body: {
			payment_date: get('payment_date').trim() || undefined,
			amount: amount ?? undefined,
			method: get('method') || undefined,
			reference_number: nullIfBlank(get('reference_number')),
			note: nullIfBlank(get('note'))
		}
	};
}

export function reasonError(get: Get, key = 'reason'): Record<string, string> {
	const m = checkReason(get(key));
	return m ? { [key]: m } : {};
}

// Label Indonesia untuk enum API (API tidak mengirim label).
// Sumber: afms-api/docs/endpoints/06-keuangan-tim-laporan.md §3.1–§3.2 dan 07-web-admin.md §4.
// Enum yang tidak dikenal ditampilkan apa adanya.

export function label(map: Record<string, string>, key: string): string {
	return map[key] ?? key;
}

export const EXPENSE_GROUP_LABEL: Record<string, string> = {
	purchase: 'Pembelian Ternak',
	feed: 'Pakan',
	medical: 'Obat & Vaksin',
	slaughter: 'Pemotongan',
	transport: 'Transport',
	labor: 'Tenaga Kerja/ABK',
	operational: 'Operasional',
	other: 'Lainnya'
};

export const EXPENSE_STATUS_LABEL: Record<string, string> = { posted: 'Posted', void: 'Void' };
export const EXPENSE_SOURCE_LABEL: Record<string, string> = { manual: 'Manual', system: 'Sistem' };

/** Lencana tabel pendapatan: `Terposting` / `Dibatalkan` (chip `Posted`/`Void` hanya di aplikasi mobile). */
export const REVENUE_STATUS_LABEL: Record<string, string> = { posted: 'Terposting', void: 'Dibatalkan' };

export const PRODUCT_GROUP_LABEL: Record<string, string> = {
	live_animal: 'Hewan hidup',
	carcass: 'Karkas',
	meat_cut: 'Daging potong',
	service: 'Jasa aqiqah & pupuk'
};

export const PARTNER_STATUS_LABEL: Record<string, string> = { active: 'Aktif', settled: 'Lunas' };
export const PARTNER_SCHEME_LABEL: Record<string, string> = { profit_sharing: 'Bagi hasil', custody: 'Titip ternak' };
export const CONTRACT_STATUS_LABEL: Record<string, string> = { active: 'Aktif', completed: 'Selesai' };

export const CLAIM_KIND_LABEL: Record<string, string> = { mortality: 'Kematian', cost: 'Biaya', other: 'Lainnya' };
export const CLAIM_STATUS_LABEL: Record<string, string> = { open: 'Terbuka', approved: 'Disetujui', rejected: 'Ditolak' };
export const SETTLEMENT_STATUS_LABEL: Record<string, string> = {
	draft: 'Draft',
	approved: 'Disetujui',
	paid: 'Dibayar',
	cancelled: 'Dibatalkan'
};
export const SETTLEMENT_LINE_LABEL: Record<string, string> = {
	profit_share: 'Bagi hasil',
	cost_deduction: 'Potongan biaya',
	claim: 'Klaim',
	manual: 'Manual'
};

export const PERIOD_STATUS_LABEL: Record<string, string> = { closed: 'Ditutup (CLOSED)', open: 'Dibuka kembali' };

export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';

export const expenseStatusTone = (s: string): Tone => (s === 'posted' ? 'success' : s === 'void' ? 'danger' : 'neutral');
export const revenueStatusTone = expenseStatusTone;
export const sourceTone = (s: string): Tone => (s === 'system' ? 'info' : 'neutral');
export const partnerStatusTone = (s: string): Tone => (s === 'active' ? 'success' : 'neutral');
export const contractStatusTone = partnerStatusTone;
export const claimStatusTone = (s: string): Tone => (s === 'open' ? 'warning' : s === 'approved' ? 'success' : s === 'rejected' ? 'danger' : 'neutral');
export const settlementStatusTone = (s: string): Tone =>
	s === 'paid' ? 'success' : s === 'approved' ? 'info' : s === 'cancelled' ? 'danger' : 'neutral';
export const periodStatusTone = (s: string): Tone => (s === 'closed' ? 'danger' : s === 'open' ? 'success' : 'neutral');

export const ADJUSTMENT_KIND_LABEL: Record<string, string> = { expense_correction: 'Koreksi Biaya', revenue_correction: 'Koreksi Pendapatan' };
export const ADJUSTMENT_STATUS_LABEL: Record<string, string> = { pending: 'Menunggu', approved: 'Disetujui', rejected: 'Ditolak' };
export const adjustmentStatusTone = (s: string): Tone => (s === 'pending' ? 'warning' : s === 'approved' ? 'success' : s === 'rejected' ? 'danger' : 'neutral');
export const LEDGER_DIRECTION_LABEL: Record<string, string> = { increase: 'Menambah kewajiban', decrease: 'Mengurangi kewajiban' };
export const PAY_METHOD_LABEL: Record<string, string> = { transfer: 'Transfer', cash: 'Tunai' };

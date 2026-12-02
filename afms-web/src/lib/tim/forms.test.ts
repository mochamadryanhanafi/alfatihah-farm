import { describe, expect, it } from 'vitest';
import {
	employeeBody,
	inviteBody,
	isIsoDate,
	jakartaToday,
	mapError,
	noteBody,
	parseNominal,
	payrollCreateBody,
	payrollUpdateBody,
	salaryBody,
	taskFormBody,
	validateEmployee,
	validateInvite,
	validateNote,
	validatePay,
	validatePayrollCreate,
	validatePayrollUpdate,
	validateReason,
	validateSalary,
	validateTask
} from './forms';

describe('nominal', () => {
	it('membaca rupiah bulat dan menolak selain itu', () => {
		expect(parseNominal('2400000')).toBe(2400000);
		expect(parseNominal('Rp 2.400.000')).toBe(2400000);
		expect(parseNominal('0')).toBe(0);
		expect(parseNominal('-5')).toBeNull();
		expect(parseNominal('1,5')).toBeNull();
		expect(parseNominal('')).toBeNull();
	});
	it('tanggal ISO sah', () => {
		expect(isIsoDate('2026-11-26')).toBe(true);
		expect(isIsoDate('2026-02-30')).toBe(false);
		expect(isIsoDate('26-11-2026')).toBe(false);
		expect(jakartaToday(new Date('2026-11-26T20:00:00Z'))).toBe('2026-11-27');
	});
});

describe('ABK', () => {
	const ok = { name: 'Budi', phone: '', position_id: '', join_date: '', status: 'active', notes: '', pen_id: '', block_id: '', shift: '' };
	it('semua galat sekaligus dengan pesan persis kontrak', () => {
		const e = validateEmployee({ ...ok, name: ' ', phone: '12', join_date: '2026-13-01', notes: 'x'.repeat(501), pen_id: 'p' }, true);
		expect(e).toEqual({
			name: 'Nama wajib diisi.',
			phone: 'Nomor telepon tidak valid.',
			join_date: 'Tanggal masuk tidak valid.',
			notes: 'Catatan maksimal 500 karakter.',
			placement: 'Lengkapi kandang, blok, dan shift.'
		});
		expect(validateEmployee({ ...ok, name: 'x'.repeat(101) }, true).name).toBe('Nama maksimal 100 karakter.');
		expect(validateEmployee({ ...ok, phone: '0812-3456 7890' }, true)).toEqual({});
	});
	it('body: placement hanya saat tambah dan lengkap; PATCH membawa version tanpa placement', () => {
		const b = employeeBody({ ...ok, pen_id: 'p', block_id: 'b', shift: 'morning' }, { create: true });
		expect(b.placement).toEqual({ pen_id: 'p', block_id: 'b', shift: 'morning' });
		expect(employeeBody(ok, { create: true }).placement).toBeNull();
		const u = employeeBody({ ...ok, pen_id: 'p', block_id: 'b', shift: 'morning' }, { create: false, version: 4 });
		expect(u.version).toBe(4);
		expect('placement' in u).toBe(false);
	});
	it('gaji pokok: wajib, tidak negatif, batas atas', () => {
		expect(validateSalary({ base_salary_amount: '', incentive_amount: '', deduction_amount: '' })).toEqual({ base_salary_amount: 'Gaji pokok wajib diisi.' });
		expect(validateSalary({ base_salary_amount: '-1', incentive_amount: '-2', deduction_amount: '' })).toEqual({ base_salary_amount: 'Nominal tidak boleh negatif.', incentive_amount: 'Nominal tidak boleh negatif.' });
		expect(validateSalary({ base_salary_amount: '2400000', incentive_amount: '', deduction_amount: '' })).toEqual({});
		expect(salaryBody({ base_salary_amount: '2400000', incentive_amount: '', deduction_amount: '5' }, 3)).toEqual({ version: 3, base_salary_amount: 2400000, incentive_amount: 0, deduction_amount: 5 });
	});
	it('undangan: email wajib dan berformat', () => {
		expect(validateInvite({ email: '' }).email).toBe('Email wajib diisi.');
		expect(validateInvite({ email: 'abc' }).email).toBe('Format email tidak valid.');
		expect(validateInvite({ email: 'a@b.co' })).toEqual({});
		expect(inviteBody({ email: ' a@b.co ', role_id: '' })).toEqual({ email: 'a@b.co', role_id: null });
	});
});

describe('Tugas', () => {
	const base = { source: 'template', template_id: 't', title: '', category_id: '', date: '2026-11-26', pic_employee_id: 'p', pen_id: '', block_id: '', notes: '' };
	it('galat sesuai sumber', () => {
		expect(validateTask({ ...base, template_id: '', date: '', pic_employee_id: '' }, [])).toEqual({ template_id: 'Jobdesk wajib dipilih.', date: 'Tanggal wajib diisi.', pic_employee_id: 'PIC wajib dipilih.' });
		expect(validateTask({ ...base, source: 'custom', template_id: '', title: '' }, []).title).toBe('Nama tugas wajib diisi.');
		expect(validateTask({ ...base, source: 'custom', title: 'x'.repeat(81) }, []).title).toBe('Nama tugas maksimal 80 karakter.');
		expect(validateTask({ ...base, source: 'lain' }, []).source).toBe('Sumber pekerjaan tidak valid.');
		expect(validateTask({ ...base, block_id: 'b' }, []).block_id).toBe('Pilih kandang dahulu.');
		expect(validateTask(base, ['p']).assistant_employee_ids).toBe('Petugas tambahan tidak valid.');
		expect(validateTask(base, ['a', 'a']).assistant_employee_ids).toBe('Petugas tambahan tidak valid.');
		expect(validateTask(base, ['a', 'b'])).toEqual({});
	});
	it('body mengosongkan pasangan sumber lama dan blok tanpa kandang', () => {
		expect(taskFormBody({ ...base, title: 'abaikan', block_id: 'b' }, ['a'], 2)).toMatchObject({ source: 'template', template_id: 't', title: null, block_id: null, assistant_employee_ids: ['a'], version: 2 });
		expect(taskFormBody({ ...base, source: 'custom', template_id: 'x', title: ' Sapu ', pen_id: 'k', block_id: 'b' }, [])).toMatchObject({ template_id: null, title: 'Sapu', block_id: 'b' });
	});
});

describe('Slip gaji', () => {
	it('buat: validasi per mode', () => {
		expect(validatePayrollCreate({ mode: '' }, '2026-11').mode).toBe('Pilih mode pembuatan slip.');
		expect(validatePayrollCreate({ mode: 'all_active', month: '' }, '2026-11').month).toBe('Bulan wajib diisi.');
		expect(validatePayrollCreate({ mode: 'all_active', month: '2026-12' }, '2026-11').month).toBe('Bulan tidak boleh di masa depan.');
		expect(validatePayrollCreate({ mode: 'all_active', month: '2026-10' }, '2026-11')).toEqual({});
		expect(validatePayrollCreate({ mode: 'single', employee_id: '', period_from: '', period_to: '' }, '2026-11')).toEqual({ employee_id: 'ABK wajib dipilih.', period_from: 'Tanggal mulai dan selesai wajib diisi.' });
		expect(validatePayrollCreate({ mode: 'single', employee_id: 'e', period_from: '2026-11-10', period_to: '2026-11-01' }, '2026-11').period_from).toBe('Tanggal mulai tidak boleh setelah tanggal selesai.');
		expect(validatePayrollCreate({ mode: 'single', employee_id: 'e', period_from: '2025-01-01', period_to: '2026-11-01' }, '2026-11').period_from).toBe('Rentang periode maksimal 366 hari.');
		expect(validatePayrollCreate({ mode: 'single', employee_id: 'e', period_from: '2026-11-01', period_to: '2026-11-30', note: 'x'.repeat(301) }, '2026-11').note).toBe('Catatan terlalu panjang.');
		expect(payrollCreateBody({ mode: 'all_active', month: '2026-10', note: '' })).toEqual({ mode: 'all_active', month: '2026-10', note: null });
		expect(payrollCreateBody({ mode: 'single', employee_id: 'e', period_from: '2026-11-01', period_to: '2026-11-30', note: 'n' })).toEqual({ mode: 'single', employee_id: 'e', period_from: '2026-11-01', period_to: '2026-11-30', note: 'n' });
	});
	it('ubah: nominal tidak negatif, version terkirim', () => {
		const v = { base_salary_amount: '1', incentive_amount: '2', overtime_amount: '-3', performance_bonus_amount: '', deduction_amount: '0', note: '' };
		expect(validatePayrollUpdate(v)).toEqual({ overtime_amount: 'Nominal tidak boleh negatif.', performance_bonus_amount: 'Bonus performa wajib diisi.' });
		expect(payrollUpdateBody({ ...v, overtime_amount: '3', performance_bonus_amount: '4' }, 7)).toEqual({ version: 7, base_salary_amount: 1, incentive_amount: 2, overtime_amount: 3, performance_bonus_amount: 4, deduction_amount: 0, note: null });
	});
	it('alasan batal 5–500 karakter', () => {
		expect(validateReason('   abc ')).toBe('Alasan wajib diisi (minimal 5 karakter).');
		expect(validateReason('x'.repeat(501))).toBe('Alasan maksimal 500 karakter.');
		expect(validateReason('Salah angka')).toBeNull();
	});
	it('bayar: metode dan tanggal', () => {
		expect(validatePay({ payment_method: '', paid_date: '' }, '2026-11-26')).toEqual({ payment_method: 'Metode wajib dipilih.', paid_date: 'Tanggal bayar wajib diisi.' });
		expect(validatePay({ payment_method: 'cash', paid_date: '2026-11-27' }, '2026-11-26').paid_date).toBe('Tanggal bayar tidak boleh di masa depan.');
		expect(validatePay({ payment_method: 'transfer', paid_date: '2026-11-26' }, '2026-11-26')).toEqual({});
	});
});

describe('Catatan performa', () => {
	it('salah satu catatan atau nilai; nilai 0–100', () => {
		expect(validateNote({ note: '', bonus_score: '' }).note).toBe('Isi catatan atau nilai tambahan.');
		expect(validateNote({ note: '', bonus_score: '101' }).bonus_score).toBe('Nilai harus antara 0 dan 100.');
		expect(validateNote({ note: '', bonus_score: '-1' }).bonus_score).toBe('Nilai harus antara 0 dan 100.');
		expect(validateNote({ note: '', bonus_score: '0' })).toEqual({});
		expect(validateNote({ note: 'Rapi', bonus_score: '' })).toEqual({});
		expect(noteBody({ month: '2026-11', note: ' ', bonus_score: '5' })).toEqual({ month: '2026-11', note: null, bonus_score: 5 });
	});
});

describe('pemetaan galat API', () => {
	it('field dikenal → per field; lainnya → extra', () => {
		const m = mapError({ status: 422, code: 'validation_failed', message: 'Ada isian yang belum benar.', fields: [{ field: 'name', code: 'required', message: 'Nama wajib diisi.' }, { field: 'zzz', code: 'x', message: 'Lain.' }] }, ['name']);
		expect(m).toEqual({ banner: 'Ada isian yang belum benar.', errors: { name: 'Nama wajib diisi.' }, extra: ['Lain.'], code: 'validation_failed' });
	});
});

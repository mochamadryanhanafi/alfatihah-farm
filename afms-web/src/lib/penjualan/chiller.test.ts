import { describe, expect, it } from 'vitest';
import { buildChillerBody, fromLocalInput, normalizeDecimal, toLocalInput } from './chiller';

describe('chiller: konversi waktu Jakarta', () => {
	it('ISO dengan offset → datetime-local WIB', () => {
		expect(toLocalInput('2026-11-25T08:30:00+07:00')).toBe('2026-11-25T08:30');
		expect(toLocalInput('2026-11-25T01:30:00Z')).toBe('2026-11-25T08:30');
		expect(toLocalInput('2026-11-25T23:30:00Z')).toBe('2026-11-26T06:30');
	});
	it('tak valid/kosong → string kosong', () => {
		expect(toLocalInput(null)).toBe('');
		expect(toLocalInput('bukan-tanggal')).toBe('');
	});
	it('datetime-local → ISO +07:00', () => {
		expect(fromLocalInput('2026-11-25T08:30')).toBe('2026-11-25T08:30:00+07:00');
		expect(fromLocalInput('2026-11-25T08:30:15')).toBe('2026-11-25T08:30:15+07:00');
		expect(fromLocalInput('')).toBeNull();
		expect(fromLocalInput('25/11/2026')).toBeNull();
	});
	it('bolak-balik stabil', () => {
		expect(toLocalInput(fromLocalInput('2026-01-01T00:05'))).toBe('2026-01-01T00:05');
	});
});

describe('chiller: badan PUT', () => {
	it('desimal koma → titik', () => {
		expect(normalizeDecimal(' 12,5 ')).toBe('12.5');
		expect(normalizeDecimal('1 200')).toBe('1200');
	});
	it('simpan: rute, jarak, jam, version; alasan hanya bila diisi', () => {
		const b = buildChillerBody({ route: ' Boyolali - Solo ', distance_km: '45,5', depart_at: '2026-11-25T08:00', return_at: '2026-11-25T18:00', reason: '', version: 3, clear: false });
		expect(b).toEqual({ route: 'Boyolali - Solo', distance_km: '45.5', depart_at: '2026-11-25T08:00:00+07:00', return_at: '2026-11-25T18:00:00+07:00', version: 3 });
	});
	it('jam kosong dikirim null (server yang menolak)', () => {
		const b = buildChillerBody({ route: '', distance_km: '', depart_at: '', return_at: '', reason: 'koreksi rute', version: undefined, clear: false });
		expect(b.depart_at).toBeNull();
		expect(b.return_at).toBeNull();
		expect(b.reason).toBe('koreksi rute');
		expect('version' in b).toBe(false);
	});
	it('hapus lampiran: hanya clear + version + alasan', () => {
		expect(buildChillerBody({ route: 'x', distance_km: '1', depart_at: '', return_at: '', reason: 'salah isi', version: 2, clear: true })).toEqual({ clear: true, version: 2, reason: 'salah isi' });
	});
});

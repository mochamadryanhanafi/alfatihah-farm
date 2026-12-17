// Ekstrak DATA PAKAN ALFATIHAH FARM.xlsx → ../feed-purchases.csv + ../feed-usage.csv (dipakai `api import-real-feed`).
// Jalankan dari folder ini: node extract-feed.cjs
const fs = require('fs');
const path = require('path');
const { open, excelDate, toCSV } = require('./xlsx.cjs');

const wb = open(path.join(__dirname, '../../DATA PAKAN ALFATIHAH FARM.xlsx'));
const num = (v) => { const n = Number(String(v).trim()); return Number.isFinite(n) ? n : NaN; };
const clean = (v) => String(v ?? '').replace(/\s+/g, ' ').trim();

// --- PEMBELIAN PAKAN -----------------------------------------------------------------------------------
const P = wb.rows('PEMBELIAN PAKAN');
const pur = [];
for (const r of P.slice(1)) {
  if (!clean(r[4])) continue;
  const problems = [];
  const date = excelDate(r[1]);
  const qty = num(r[5]), price = num(r[6]), total = num(r[7]);
  if (!date) problems.push('tanggal_kirim_tidak_valid');
  if (!(qty > 0)) problems.push('jumlah_kosong');
  if (!(price > 0)) problems.push('harga_kosong');
  if (qty > 0 && price > 0 && Math.abs(qty * price - total) > 1) problems.push('total_tidak_cocok');
  const st = clean(r[11]).toLowerCase();
  let pay = '';
  if (st.startsWith('sudah')) pay = 'paid'; else if (st.startsWith('belum')) pay = 'unpaid'; else problems.push('status_bayar_tidak_dikenal');
  const paid = pay === 'paid' ? excelDate(r[12]) : '';
  if (pay === 'paid' && !paid) problems.push('tanggal_bayar_kosong');
  pur.push([clean(r[0]).replace(/\.0$/, ''), date, clean(r[4]), qty, price, total, clean(r[8]), clean(r[9]), clean(r[10]), pay, paid, clean(r[13]), clean(r[14]), problems.join(';')]);
}
fs.writeFileSync(path.join(__dirname, '../feed-purchases.csv'), toCSV(
  ['src_no', 'delivery_date', 'item', 'qty', 'unit_price', 'total', 'supplier', 'pen', 'invoice_no', 'payment_status', 'paid_date', 'pic', 'notes', 'problems'], pur));

// --- PEMAKAIAN PAKAN HARIAN ----------------------------------------------------------------------------
const U = wb.rows('PEMAKAIAN PAKAN HARIAN');
const slot = { pagi: 'morning', siang: 'midday', sore: 'evening', malam: 'night' };
const use = [];
for (const r of U.slice(1)) {
  const date = excelDate(r[1]);
  const q = [6, 7, 8, 9, 10, 11].map((c) => { const n = num(r[c]); return n > 0 ? n : 0; });
  if (!date && q.every((x) => x === 0)) continue;
  const problems = [];
  if (!date) problems.push('tanggal_tidak_valid');
  if (!clean(r[4])) problems.push('kandang_kosong');
  const ts = slot[clean(r[5]).toLowerCase()] || '';
  if (!ts) problems.push('waktu_pemberian_tidak_dikenal');
  if (q.every((x) => x === 0)) problems.push('tanpa_jumlah');
  use.push([clean(r[0]).replace(/\.0$/, ''), date, clean(r[4]), ts, ...q, clean(r[12]), problems.join(';')]);
}
fs.writeFileSync(path.join(__dirname, '../feed-usage.csv'), toCSV(
  ['src_no', 'date', 'pen', 'time_slot', 'cf_kg', 'hijauan_kg', 'cf_gm_kg', 'kangkung_karung', 'pollard_kg', 'sentrat_sapi_kg', 'notes', 'problems'], use));

const bad = (rows) => rows.filter((r) => r[r.length - 1]).length;
console.log(`feed-purchases.csv: ${pur.length} baris (${bad(pur)} bermasalah)`);
console.log(`feed-usage.csv    : ${use.length} baris (${bad(use)} bermasalah)`);

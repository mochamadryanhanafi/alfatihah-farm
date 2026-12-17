// Ekstrak produksi daging & penjualan daging → staging/slaughter.csv + staging/meat-sales.csv.
// Jalankan dari folder data-real:  node staging/tools/extract-slaughter.cjs
//
// Sumber:
// - DATABASE HEWAN ALFATIHAH FARM 2026.xlsx, sheet "HEWAN KELUAR (PRODUKSI DAGING)" (132 ekor) + MASTER DATA
//   (data masuk tiap ekor, dipakai bila ternaknya belum ada di aplikasi);
// - PENJUALAN HEWAN ALFATIHAH FARM penjualan daging potong.xlsx, sheet "PENJUALAN DAGING DOMBA" (7 invoice).
//
// Keputusan pengguna (17 Des 2026): semua karkas dianggap sudah keluar cold storage (tidak membuat stok gudang);
// penjualan daging diimpor sebagai invoice (baris daging per kg + biaya chiller/driver/e-toll), stok tidak dikurangi;
// ternak yang di aplikasi sudah berstatus lain dilewati & dilaporkan (dicek importer terhadap database).
const fs = require('fs');
const path = require('path');
const x = require('./xlsx.cjs');

const num = (v) => {
  const s = String(v ?? '').trim();
  if (!s || s === '-') return null;
  const n = Number(s);
  return Number.isFinite(n) ? n : null;
};
const str = (v) => String(v ?? '').trim();
const up = (v) => str(v).toUpperCase();

// ---------- MASTER DATA ----------
const db = x.open('DATABASE HEWAN ALFATIHAH FARM 2026.xlsx');
const master = new Map(); // raw & eartag aktif → baris
const masterDup = new Set();
for (const r of db.rows('MASTER DATA').slice(1)) {
  const raw = up(r[1]);
  if (!raw) continue;
  const parts = raw.split('/').map((s) => s.trim()).filter(Boolean);
  const info = {
    raw: str(r[1]), entry_date: x.excelDate(r[2]), initial_kg: num(r[5]), sex: str(r[6]), breed: str(r[7]),
    supplier: str(r[9]) === '-' ? '' : str(r[9]), pen_awal: str(r[10]), blok_awal: str(r[11]),
    pen_terkini: str(r[12]), blok_terkini: str(r[13]), origin: str(r[14]), last_kg: num(r[18]), status: str(r[21]),
  };
  for (const k of new Set([raw, parts[parts.length - 1]])) {
    if (master.has(k) && master.get(k).raw !== info.raw) masterDup.add(k);
    master.set(k, info);
  }
}

const sexMap = { jantan: 'male', betina: 'female' };
const originMap = { kelahiran: 'born_on_farm', pembelian: 'purchase' };

const prod = db.rows('HEWAN KELUAR (PRODUKSI DAGING)').slice(1).filter((r) => str(r[4]));
const slaughter = prod.map((r) => {
  const raw = str(r[4]);
  const parts = up(raw).split('/').map((s) => s.trim()).filter(Boolean);
  const eartag = parts[parts.length - 1];
  const key = master.has(up(raw)) ? up(raw) : eartag;
  const m = master.get(key);
  const problems = [];
  if (!m) problems.push('tidak_ada_di_master_data');
  if (masterDup.has(key)) problems.push('eartag_ganda_di_master_data');
  const date = x.excelDate(r[1]);
  const live = num(r[5]);
  const carc = num(r[9]);
  if (!date) problems.push('tanggal_kosong');
  if (!live || !carc) problems.push('bobot_kosong');
  else if (carc > live) problems.push('karkas_lebih_berat_dari_hidup');
  const sex = m ? sexMap[m.sex.toLowerCase()] || '' : '';
  const origin = m ? originMap[m.origin.toLowerCase()] || '' : '';
  if (m && !sex) problems.push('jenis_kelamin_tak_dikenal');
  if (m && !origin) problems.push('asal_tak_dikenal');
  if (m && m.entry_date && date && m.entry_date > date) problems.push('tanggal_masuk_setelah_potong');
  let initial = m ? m.initial_kg ?? m.last_kg ?? null : null;
  let initialSrc = m ? (m.initial_kg != null ? 'bobot_masuk' : m.last_kg != null ? 'bobot_terkini' : '') : '';
  if (initial == null && live) { initial = live; initialSrc = 'bobot_hidup_saat_potong'; }
  return {
    src_no: str(r[0]).replace(/\.0$/, ''), slaughter_date: date, eartag_raw: raw, eartag,
    live_kg: live ?? '', carcass_kg: carc ?? '', jenis_hewan: str(r[6]), blok_asal: str(r[7]),
    arrived_abf: str(r[11]) === '1' ? 'yes' : 'no', out_cs: str(r[12]) === '1' ? 'yes' : 'no',
    out_cs_date: x.excelDate(r[13]), notes: str(r[14]) && !num(r[14]) ? str(r[14]) : '',
    entry_date: m ? m.entry_date || date : '', sex, breed_name: m ? m.breed || str(r[6]) : '', origin,
    supplier_name: m ? m.supplier : '', pen: m ? m.pen_terkini || m.pen_awal : '', pen_awal: m ? m.pen_awal : '',
    blok_awal: m ? m.blok_awal : '', initial_weight_kg: initial ?? '', initial_weight_source: initialSrc,
    master_status: m ? m.status : '', problems: problems.join(';'),
  };
});

// Eartag sama dipotong dua kali = ambigu.
const cnt = new Map();
for (const s of slaughter) cnt.set(s.eartag, (cnt.get(s.eartag) || 0) + 1);
for (const s of slaughter) if (cnt.get(s.eartag) > 1) s.problems = [s.problems, 'dipotong_ganda'].filter(Boolean).join(';');

const sHeader = Object.keys(slaughter[0]);
fs.writeFileSync(path.join('staging', 'slaughter.csv'), x.toCSV(sHeader, slaughter.map((o) => sHeader.map((h) => o[h]))));

// ---------- PENJUALAN DAGING ----------
const pj = x.open('PENJUALAN HEWAN ALFATIHAH FARM penjualan daging potong.xlsx');
const meat = pj.rows('PENJUALAN DAGING DOMBA').slice(1).filter((r) => num(r[4]) && str(r[18])).map((r) => {
  const kg = num(r[4]); const price = num(r[5]); const total = num(r[7]);
  const chiller = num(r[12]) || 0; const etoll = num(r[13]) || 0; const driver = num(r[15]) || 0;
  const feesTotal = num(r[16]) || 0; const bill = num(r[17]);
  const problems = [];
  if (Math.round(kg * price) !== total) problems.push('total_jual_tidak_sama_bobot_x_harga');
  if (chiller + etoll + driver !== feesTotal) problems.push('rincian_biaya_tidak_sama_total_biaya');
  if (total + feesTotal !== bill) problems.push('total_tagihan_tidak_sama');
  return {
    src_no: str(r[0]).replace(/\.0$/, ''), sale_date: x.excelDate(r[1]), weight_kg: kg, price_per_kg: price,
    total_sale: total, customer: str(r[9]), destination: str(r[10]), distance_km: num(r[11]) ?? '',
    chiller_fee: chiller, etoll_fee: etoll, driver_overtime_fee: driver, total_bill: bill, invoice_no: str(r[18]),
    paid_date: x.excelDate(r[19]), problems: problems.join(';'),
  };
});
const mHeader = Object.keys(meat[0]);
fs.writeFileSync(path.join('staging', 'meat-sales.csv'), x.toCSV(mHeader, meat.map((o) => mHeader.map((h) => o[h]))));

const bad = slaughter.filter((s) => s.problems);
console.log(`staging/slaughter.csv: ${slaughter.length} ekor, ${bad.length} bermasalah`);
for (const s of bad) console.log(`  #${s.src_no} ${s.eartag_raw}: ${s.problems}`);
const src = {}; for (const s of slaughter) src[s.initial_weight_source] = (src[s.initial_weight_source] || 0) + 1;
console.log('  sumber bobot awal:', src);
console.log(`staging/meat-sales.csv: ${meat.length} invoice, total tagihan Rp ${meat.reduce((a, m) => a + m.total_bill, 0)}`);
for (const m of meat.filter((m) => m.problems)) console.log(`  ${m.invoice_no}: ${m.problems}`);

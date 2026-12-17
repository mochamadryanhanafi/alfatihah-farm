// Ekstrak sheet "BREEDING  KELAHIRAN" (DATABASE HEWAN ALFATIHAH FARM 2026.xlsx) → staging/births.csv.
// Jalankan dari folder data-real:  node staging/tools/extract-births.cjs
//
// Keputusan pengguna (17 Des 2026):
// - cempe yang sudah ada di aplikasi: isi field "Tanggal lahir" + tautkan induk (tanggal masuk & bobot awal TIDAK
//   diubah agar ADG tetap benar);
// - cempe yang tidak ada (lahir mati tanpa eartag, cempe tak terdaftar): dilewati & dilaporkan;
// - induk/cempe boleh dicocokkan lewat eartag lama HANYA untuk format "lama/baru" (garis miring) di MASTER DATA;
//   token yang memuat "-" (mis. "K1274-K10385") tidak dipakai sebagai alias.
//
// Kolom *_candidates = eartag yang dicoba importer berurutan (pisah ";"); importer memakai yang pertama ada di farm.
const fs = require('fs');
const path = require('path');
const x = require('./xlsx.cjs');

const SRC = 'DATABASE HEWAN ALFATIHAH FARM 2026.xlsx';
const wb = x.open(SRC);
const norm = (s) => String(s ?? '').trim().replace(/\.0$/, '').toUpperCase();

// Alias eartag lama → eartag aktif dari MASTER DATA (format "lama/baru"; token terakhir = eartag aktif).
const alias = new Map(); // lama → Set(baru)
for (const r of wb.rows('MASTER DATA').slice(1)) {
  const raw = norm(r[1]);
  if (!raw.includes('/')) continue;
  const parts = raw.split('/').map((s) => s.trim()).filter(Boolean);
  const cur = parts[parts.length - 1];
  if (!cur || cur.includes('-')) continue;
  for (const old of parts.slice(0, -1)) {
    if (old.includes('-')) continue;
    if (!alias.has(old)) alias.set(old, new Set());
    alias.get(old).add(cur);
  }
}

function candidates(raw) {
  const id = norm(raw);
  if (!id || id === '-') return [];
  const parts = id.split('/').map((s) => s.trim()).filter(Boolean);
  const out = [];
  const push = (v) => { if (v && !v.includes('-') && !out.includes(v)) out.push(v); };
  push(parts[parts.length - 1]); // format lama/baru di sheet ini sendiri → token terakhir = aktif
  for (const p of parts) push(p);
  for (const p of parts) {
    const a = alias.get(p);
    if (a && a.size === 1) push([...a][0]); // alias ganda = ambigu, tidak dipakai
  }
  return out;
}

const rows = wb.rows('BREEDING  KELAHIRAN').slice(1).filter((r) => String(r[0] ?? '').trim() !== '');
const out = rows.map((r) => {
  const [no, dam, kid, tgl, , , , sex, cond, pen, blok, pic, ket] = r;
  return {
    src_no: norm(no),
    birth_date: x.excelDate(tgl),
    kid_raw: String(kid ?? '').trim(),
    kid_candidates: candidates(kid),
    dam_raw: String(dam ?? '').trim(),
    dam_candidates: candidates(dam),
    sex: String(sex ?? '').trim(),
    condition: String(cond ?? '').trim(),
    pen: String(pen ?? '').trim(),
    block: String(blok ?? '').trim(),
    pic: String(pic ?? '').trim(),
    notes: String(ket ?? '').trim(),
    problems: [],
  };
});

// Cempe yang sama muncul di >1 baris = ambigu (mis. "Cempe16" dua kali) → semua barisnya dilewati.
const seen = new Map();
for (const o of out) for (const c of o.kid_candidates.slice(0, 1)) seen.set(c, (seen.get(c) || 0) + 1);
for (const o of out) {
  if (!o.birth_date) o.problems.push('tanggal_kosong');
  if (o.kid_candidates.length === 0) o.problems.push('cempe_tanpa_eartag');
  else if (seen.get(o.kid_candidates[0]) > 1) o.problems.push('cempe_ganda');
}

const header = ['src_no', 'birth_date', 'kid_raw', 'kid_candidates', 'dam_raw', 'dam_candidates', 'sex', 'condition', 'pen', 'block', 'pic', 'notes', 'problems'];
const csvRows = out.map((o) => header.map((h) => (Array.isArray(o[h]) ? o[h].join(';') : o[h])));
const dest = path.join('staging', 'births.csv');
fs.writeFileSync(dest, x.toCSV(header, csvRows));
const prob = out.filter((o) => o.problems.length);
console.log(`${dest}: ${out.length} baris, ${prob.length} bermasalah`);
for (const o of prob) console.log(`  #${o.src_no} ${o.kid_raw || '(kosong)'}: ${o.problems.join(';')}`);

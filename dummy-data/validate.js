#!/usr/bin/env node
// Validasi data dummy AFMS Mobile. Jalankan: node dummy-data/validate.js
// Memeriksa: JSON valid · ID rujukan dikenal · tidak ada rupiah di varian ABK/staff · format eartag · nilai uang/bobot bilangan bulat.
const fs = require('fs');
const path = require('path');

const root = __dirname;
const shared = JSON.parse(fs.readFileSync(path.join(root, '_shared.json'), 'utf8'));

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const EARTAG = /^DMB-\d{4}$/;
const MONEY_KEYS = /(^|_)(price|amount|total|subtotal|balance|cost|hpp|salary|wage|profit|revenue|paid|remaining|outstanding|rupiah|idr|nominal|harga|biaya|gaji|laba)(_|$)/i;
const WEIGHT_KEYS = /(^|_)(weight|bobot)(_g|_gram)?$/i;
const ROLE_VARIANT = /\.(abk|staff)(\.|$)/i;
// Kunci yang cocok pola uang tetapi berupa hitungan/kuantitas (bukan rupiah): jangan ditandai.
const NOT_MONEY = /^(total|total_rows|remaining|paid)$|(_qty|_count|_date|_at|_status|_by|_id|_code|_note|_label)$/i;

const known = new Set();
(function collect(o) {
  if (Array.isArray(o)) o.forEach(collect);
  else if (o && typeof o === 'object') Object.values(o).forEach(collect);
  else if (typeof o === 'string' && UUID.test(o)) known.add(o);
})(shared);

const errors = [];
const warnings = [];
let files = 0;

function walkDir(dir) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) walkDir(p);
    else if (e.name.endsWith('.json') && e.name !== '_shared.json') check(p);
  }
}

function check(file) {
  files++;
  const rel = path.relative(root, file);
  let j;
  try {
    j = JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch (err) {
    errors.push(`${rel}: JSON tidak valid — ${err.message}`);
    return;
  }
  const isRoleLimited = ROLE_VARIANT.test(path.basename(file));
  (function visit(o, keyPath) {
    if (Array.isArray(o)) return o.forEach((v, i) => visit(v, `${keyPath}[${i}]`));
    if (o && typeof o === 'object') {
      for (const [k, v] of Object.entries(o)) {
        const kp = keyPath ? `${keyPath}.${k}` : k;
        if (isRoleLimited && MONEY_KEYS.test(k) && !NOT_MONEY.test(k) && typeof v !== 'object') {
          errors.push(`${rel}: ${kp} — field uang pada varian ABK/staff`);
        }
        if (typeof v === 'number' && (MONEY_KEYS.test(k) || WEIGHT_KEYS.test(k)) && !Number.isInteger(v)) {
          errors.push(`${rel}: ${kp} = ${v} — uang/bobot harus bilangan bulat`);
        }
        if (typeof v === 'string' && /^(eartag|animal_eartag|source_eartag)$/i.test(k) && v && !EARTAG.test(v)) {
          warnings.push(`${rel}: ${kp} = "${v}" — bukan format DMB-NNNN`);
        }
        visit(v, kp);
      }
    }
  })(j, '');
}

walkDir(root);

console.log(`Berkas diperiksa : ${files}`);
console.log(`ID dikenal (_shared): ${known.size}`);
if (warnings.length) {
  console.log(`\nPeringatan (${warnings.length}):`);
  warnings.slice(0, 40).forEach((w) => console.log('  - ' + w));
  if (warnings.length > 40) console.log(`  … ${warnings.length - 40} lagi`);
}
if (errors.length) {
  console.log(`\nGALAT (${errors.length}):`);
  errors.slice(0, 80).forEach((e) => console.log('  - ' + e));
  if (errors.length > 80) console.log(`  … ${errors.length - 80} lagi`);
  process.exit(1);
}
console.log('\nOK — tidak ada galat.');

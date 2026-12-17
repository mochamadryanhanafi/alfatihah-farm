// Pembaca xlsx minimal tanpa dependensi (butuh `unzip` di PATH).
// CLI  : node xlsx.cjs <file.xlsx> [namaSheet] [maksBaris]   → daftar sheet / isi beberapa baris
// Modul: const { open, excelDate } = require('./xlsx.cjs'); const wb = open(file); wb.rows('NAMA SHEET')
const { execFileSync } = require('child_process');

const dec = (s) => s.replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&apos;/g, "'").replace(/&amp;/g, '&');
const colIndex = (ref) => { let n = 0; for (const c of ref.replace(/\d+/g, '')) n = n * 26 + c.charCodeAt(0) - 64; return n - 1; };

function open(file) {
  const rd = (p) => { try { return execFileSync('unzip', ['-p', file, p], { maxBuffer: 1 << 30 }).toString('utf8'); } catch { return ''; } };
  const shared = [];
  for (const m of rd('xl/sharedStrings.xml').matchAll(/<si>([\s\S]*?)<\/si>/g)) shared.push(dec([...m[1].matchAll(/<t[^>]*>([\s\S]*?)<\/t>/g)].map((x) => x[1]).join('')));
  const wb = rd('xl/workbook.xml'), rels = rd('xl/_rels/workbook.xml.rels');
  const sheets = [...wb.matchAll(/<sheet [^>]*name="([^"]+)"[^>]*r:id="([^"]+)"/g)].map((m) => {
    const t = rels.match(new RegExp('Id="' + m[2] + '"[^>]*Target="([^"]+)"')) || rels.match(new RegExp('Target="([^"]+)"[^>]*Id="' + m[2] + '"'));
    return { name: dec(m[1]), target: t[1] };
  });
  function rows(name) {
    const s = sheets.find((x) => x.name === name);
    if (!s) throw new Error(`sheet "${name}" tidak ada di ${file}`);
    const xml = rd('xl/' + s.target.replace(/^\/?xl\//, ''));
    const out = [];
    for (const m of xml.matchAll(/<row[^>]*>([\s\S]*?)<\/row>/g)) {
      const r = [];
      for (const c of m[1].matchAll(/<c r="([A-Z]+\d+)"([^>]*?)(?:\/>|>([\s\S]*?)<\/c>)/g)) {
        const v = (c[3] || '').match(/<v>([\s\S]*?)<\/v>/);
        const is = (c[3] || '').match(/<t[^>]*>([\s\S]*?)<\/t>/);
        let val = v ? v[1] : is ? dec(is[1]) : '';
        if (/t="s"/.test(c[2]) && v) val = shared[+v[1]];
        r[colIndex(c[1])] = val;
      }
      out.push(Array.from(r, (x) => (x === undefined ? '' : String(x))));
    }
    return out;
  }
  return { sheets: sheets.map((s) => s.name), rows };
}

// Nomor seri tanggal Excel → YYYY-MM-DD ('' bila bukan tanggal).
function excelDate(v) {
  const n = Number(v);
  if (!Number.isFinite(n) || n < 30000 || n > 80000) return '';
  return new Date(Date.UTC(1899, 11, 30) + Math.round(n) * 864e5).toISOString().slice(0, 10);
}

function toCSV(header, rows) {
  const esc = (v) => { const s = v === undefined || v === null ? '' : String(v); return /[",\n\r]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s; };
  return [header, ...rows].map((r) => r.map(esc).join(',')).join('\n') + '\n';
}

module.exports = { open, excelDate, toCSV };

if (require.main === module) {
  const [file, want, max = '5'] = process.argv.slice(2);
  const wb = open(file);
  for (const name of wb.sheets) {
    if (want && name !== want) continue;
    const r = wb.rows(name).filter((x) => x.some((v) => v !== ''));
    console.log(`## ${name} — ${r.length} baris berisi`);
    r.slice(0, +max).forEach((x, i) => console.log('  ' + i + ': ' + x.join(' | ').slice(0, 400)));
  }
}

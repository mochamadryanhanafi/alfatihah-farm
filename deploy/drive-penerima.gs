// Penerima backup AFMS di Google Drive (Google Apps Script). Pasangan menu Backup di web (API modul backup).
// Dipasang di script.google.com memakai akun PEMILIK folder; langkahnya di DEPLOY-VPS.md §6b.
// Kunci TIDAK ditulis di sini: simpan di Project Settings → Script properties, nama `SECRET`.
// VPS hanya bisa MENAMBAH berkas backup ke folder ini; tidak bisa membaca atau menghapus isi Drive.
const FOLDER_ID = '1IsJHAsJnC-h144SF2laWJ8gk79LwTUNp';

// Jalankan sekali dari editor: meminta izin Drive dan memeriksa folder.
function cekFolder() {
  Logger.log('Folder siap dipakai: ' + folderTertutup_().getName());
}

function doPost(e) {
  let hasil;
  try {
    hasil = simpan_(JSON.parse(e.postData.contents));
  } catch (err) {
    hasil = { ok: false, error: String(err.message || err) };
  }
  return ContentService.createTextOutput(JSON.stringify(hasil)).setMimeType(ContentService.MimeType.JSON);
}

function simpan_(p) {
  const secret = PropertiesService.getScriptProperties().getProperty('SECRET');
  if (!secret || secret.length < 32) throw new Error('Script property SECRET belum diisi (minimal 32 karakter).');
  if (p.secret !== secret) throw new Error('Kunci salah.');
  if (!/^afms-(db-\d{8}-\d{6}\.sql|foto-\d{8}-\d{6}-\d{3}\.tar)\.gz(\.part\d{2})?$/.test(p.name)) throw new Error('Nama berkas tidak dikenal.');
  const folder = folderTertutup_();
  const bytes = Utilities.base64Decode(p.data);
  const md5 = Utilities.computeDigest(Utilities.DigestAlgorithm.MD5, bytes)
    .map((b) => ((b + 256) % 256).toString(16).padStart(2, '0')).join('');
  if (md5 !== p.md5) throw new Error('Berkas rusak saat dikirim.');
  folder.createFile(Utilities.newBlob(bytes, 'application/gzip', p.name));
  return { ok: true, md5: md5 };
}

// Isi backup = data customer, transaksi, akun, dan foto. Folder yang bisa dibuka lewat tautan ditolak.
function folderTertutup_() {
  const folder = DriveApp.getFolderById(FOLDER_ID);
  if (folder.getSharingAccess() !== DriveApp.Access.PRIVATE) {
    throw new Error('Folder Drive masih terbuka lewat tautan. Ubah akses umum ke "Dibatasi" dulu.');
  }
  return folder;
}

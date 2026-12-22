/**
 * Tema tampilan web: terang (bawaan) atau gelap. Disimpan di cookie biasa (bukan rahasia, boleh dibaca JS) agar server
 * langsung merender `<html data-theme>` yang benar tanpa kedip putih saat halaman dimuat (pola sama dengan NAV_MINI_COOKIE).
 * Nilai warna ada di tokens.css (`:root[data-theme='dark']`).
 */
export type Theme = 'light' | 'dark';

export const THEME_COOKIE = 'afms_theme';
export const THEME_MAX_AGE = 60 * 60 * 24 * 365;

/** Nilai cookie tidak dikenal/kosong → terang. */
export function parseTheme(v: string | null | undefined): Theme {
	return v === 'dark' ? 'dark' : 'light';
}

export const otherTheme = (t: Theme): Theme => (t === 'dark' ? 'light' : 'dark');

/** Label aksesibel tombol ganti tema (aksi yang akan terjadi). TODO(design): belum ada di DESIGN.md. */
export const themeToggleLabel = (t: Theme): string => (t === 'dark' ? 'Ganti ke tema terang' : 'Ganti ke tema gelap');

/** Sisipkan tema ke placeholder `%afms.theme%` di app.html (hanya nilai yang sudah divalidasi). */
export function applyThemeToHtml(html: string, t: Theme): string {
	return html.replace('%afms.theme%', t);
}

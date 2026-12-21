/**
 * Kop PDF di server hanya membaca PNG/JPEG. Logo WebP diubah menjadi PNG di browser sebelum diunggah
 * (transparansi tetap), sekaligus diperkecil bila sisi terpanjangnya > LOGO_MAX_PX agar tetap di bawah 2 MB.
 * Gagal mengubah (browser lama / berkas rusak) → berkas asli dipakai; API tetap memvalidasi.
 */
export const LOGO_MAX_PX = 1024;

export async function logoForUpload(file: File): Promise<File> {
	if (file.type !== 'image/webp' || typeof createImageBitmap !== 'function') return file;
	try {
		const bmp = await createImageBitmap(file);
		const scale = Math.min(1, LOGO_MAX_PX / Math.max(bmp.width, bmp.height));
		const canvas = document.createElement('canvas');
		canvas.width = Math.max(1, Math.round(bmp.width * scale));
		canvas.height = Math.max(1, Math.round(bmp.height * scale));
		const ctx = canvas.getContext('2d');
		if (!ctx) return file;
		ctx.drawImage(bmp, 0, 0, canvas.width, canvas.height);
		bmp.close();
		const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
		if (!blob) return file;
		return new File([blob], file.name.replace(/\.webp$/i, '') + '.png', { type: 'image/png' });
	} catch {
		return file;
	}
}

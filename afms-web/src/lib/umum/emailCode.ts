// Kode email (kontrak 01 §5.23).

export interface CodeResult {
	/** Alamat tersamar; hanya bila terkirim. */
	sent?: string;
	message?: string;
	/** Detik sampai tombol kirim boleh ditekan lagi. */
	wait: number;
}

export type CodePurpose = 'first_login' | 'change_password';

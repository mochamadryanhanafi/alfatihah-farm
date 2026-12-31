// Tipe respons API (kontrak: afms-api/docs/endpoints/01-inti-umum.md §4).

export interface LinkedEmployee {
	id: string;
	name: string;
}

export interface FarmAccess {
	id: string;
	name: string;
	short_name: string;
	location: string | null;
	role_code: string;
	role_label: string;
	permissions: string[];
	can_manage_on_web: boolean;
	employee: LinkedEmployee | null;
}

export interface Me {
	id: string;
	name: string;
	display_name: string;
	email: string;
	phone: string | null;
	language: 'id' | 'en';
	version: number;
	/** Password buatan admin belum diganti: hanya /verifikasi-akun yang bisa dipakai. */
	must_change_password: boolean;
	/** Ubah password memerlukan kode email. */
	password_code_required: boolean;
	farms: FarmAccess[];
}

export interface TokenPair {
	access_token: string;
	refresh_token: string;
	token_type: string;
	expires_in: number;
	refresh_expires_at: string;
}

export interface LoginResult extends TokenPair {
	user: Me;
}

export interface ApiFieldError {
	field: string;
	code: string;
	message: string;
}

/** Galat dari API (KONV §6) atau galat jaringan (status 0). */
export interface ApiError {
	status: number;
	code: string;
	message: string;
	fields: ApiFieldError[];
	requestId?: string;
	retryAfter?: number;
}

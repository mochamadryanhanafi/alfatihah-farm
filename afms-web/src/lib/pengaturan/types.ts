// Tipe respons API Pengaturan. Kontrak: afms-api/docs/endpoints/07-web-admin.md §5.4–§5.7, §6.1–§6.5.

export interface Ref {
	id: string;
	name: string;
}

export interface GeneralSettings {
	version: number;
	company: {
		name: string;
		tagline: string | null;
		address: string | null;
		phone: string | null;
		email: string | null;
		payment_info: string | null;
		logo: { url: string; content_type: string; size: number } | null;
	};
	operations: {
		animal_id_prefix: string;
		weight_change_threshold_percent: number;
		max_weight_g: number;
		pen_utilization_warning_percent: number;
		default_block_capacity: number;
		enforce_block_capacity: boolean;
		near_expiry_days: number;
		/** 💰 — hanya ada bila pemanggil boleh melihatnya (finance.view atau settings.manage); sumber
		 *  harga bawaan form Catat Kematian (afms-api 02-ternak.md §5.26/§5.27). */
		mortality_default_price_per_kg_amount?: number | null;
	};
	updated_at?: string;
}

export type NumberingStyle = 'simple' | 'formal';
export type NumberingDoc = 'sales_order' | 'weigh_note' | 'invoice' | 'receipt' | 'delivery_note';

export interface NumberingSettings {
	version: number;
	style: NumberingStyle;
	formal_fixed_code: string | null;
	prefixes: Record<NumberingDoc, string>;
	examples: Partial<Record<NumberingDoc, string>>;
}

export interface Signer {
	name: string | null;
	title: string | null;
	signature: { url: string } | null;
}

export interface DocumentTemplates {
	version: number;
	bank: { name: string | null; account_number: string | null; account_holder: string | null };
	signatory: { name: string | null; title: string | null };
	default_tax_percent: number;
	invoice_footer: string | null;
	receipt: { instagram: string | null; admin_phone: string | null; note: string | null; receiver: Signer; approver: Signer };
	/** 💰 — hanya ada bila pemanggil boleh melihatnya (finance.view atau settings.manage). */
	chiller: {
		rate_per_km_amount?: number;
		driver_overtime_rate_per_hour_amount?: number;
		work_start_time: string;
		work_end_time: string;
	};
}

export interface LanguageSettings {
	default_language: 'id' | 'en';
	supported: string[];
	version: number;
}

export interface SystemInfo {
	app: { api_version: string; build: string; web_version: string | null };
	runtime: { environment: string; time_zone: string; server_time: string };
	database: { engine: string; version: string; status: string };
	data: { counts: { key: string; label: string; count: number }[]; last_alert_at: string | null };
	maintenance_notes: string[];
}

export interface ApiToken {
	id: string;
	name: string;
	prefix: string;
	user: { id: string; name: string };
	created_at: string;
	last_used_at: string | null;
	expires_on: string | null;
	farm: Ref;
}

export type FieldType = 'string' | 'text' | 'integer' | 'decimal' | 'boolean' | 'date' | 'time' | 'enum' | 'ref' | 'money' | 'gram' | 'percent';

export interface DatasetField {
	key: string;
	label: string;
	type: FieldType;
	required: boolean;
	read_only: boolean;
	max_length: number | null;
	min: number | null;
	max: number | null;
	enum: string[] | null;
	ref: string | null;
	is_money: boolean;
}

export interface Dataset {
	key: string;
	group: string;
	label: string;
	count: number;
	scope: 'farm' | 'organization';
	can_create: boolean;
	can_delete: boolean;
	write_permission: string;
	fields: DatasetField[];
	filters: string[];
}

/** Objek datar: bidang umum + field khusus dataset (nama persis katalog). */
export type DatasetRecord = {
	id: string;
	code: string | null;
	name: string;
	is_active: boolean;
	usage_count: number;
	created_at?: string;
	updated_at?: string;
	version?: number;
	allowed_actions: string[];
} & Record<string, unknown>;

export interface Role {
	id: string;
	code: string;
	name: string;
	description: string | null;
	is_system: boolean;
	home_variant: string;
	can_manage_on_web: boolean;
	user_count: number;
	permission_count: number;
	permissions?: string[];
	version?: number;
	allowed_actions: string[];
}

export interface PermissionModule {
	module: string;
	label: string;
	wildcard: string;
	actions: { key: string; permission: string; label: string; grantable: boolean }[];
}

export interface User {
	id: string;
	name: string;
	email: string;
	phone: string | null;
	language: 'id' | 'en';
	status: 'active' | 'invited' | 'inactive';
	is_active: boolean;
	last_login_at: string | null;
	memberships: { farm: Ref; role: { id: string; code: string; name: string } }[];
	employee: Ref | null;
	invitation: { sent_at: string; expires_at: string } | null;
	email_verified_at?: string | null;
	must_change_password?: boolean;
	version?: number;
	allowed_actions: string[];
}

export interface Change {
	field: string;
	label: string;
	old?: unknown;
	new?: unknown;
	is_redacted: boolean;
}

export interface AuditLog {
	id: string;
	occurred_at: string;
	actor: Ref | null;
	action: string;
	module: string;
	record_type: string;
	record_id: string | null;
	record_label: string | null;
	changes_preview?: Change[];
	changes?: Change[];
	reason: string | null;
	ip: string | null;
	user_agent?: string | null;
	request_id: string;
}

// Label Indonesia untuk enum API (API tidak mengirim label). Sumber: afms-api/docs/endpoints/02-ternak.md §enum.

export const CONDITION_LABEL: Record<string, string> = {
	healthy: 'Sehat',
	sick: 'Sakit',
	weak: 'Lemah',
	nursing: 'Menyusui',
	weaned: 'Sapih',
	adapting: 'Adaptasi Ternak Baru'
};

export const STATUS_LABEL: Record<string, string> = {
	active: 'Aktif',
	dead: 'Mati',
	sold_alive: 'Terjual Hidup',
	slaughtered: 'Dipotong',
	exited: 'Keluar'
};

export const SEVERITY_LABEL: Record<string, string> = {
	important: 'Penting',
	warning: 'Peringatan',
	info: 'Info'
};

/** Enum tak dikenal ditampilkan apa adanya (jangan menyembunyikan data baru dari server). */
export const label = (map: Record<string, string>, key: string): string => map[key] ?? key;

import { describe, expect, it } from 'vitest';
import { manualLink } from './invitation';

describe('manualLink', () => {
	it('tautan hanya untuk undangan manual', () => {
		expect(manualLink({ delivery: 'manual', setup_url: 'https://x/a' })).toEqual({ setupUrl: 'https://x/a', setupFailed: false });
		expect(manualLink({ delivery: 'manual', setup_url: 'https://x/a', delivery_failed: true })).toEqual({ setupUrl: 'https://x/a', setupFailed: true });
		expect(manualLink({ delivery: 'email' })).toEqual({ setupUrl: null, setupFailed: false });
		expect(manualLink(undefined)).toEqual({ setupUrl: null, setupFailed: false });
	});
});

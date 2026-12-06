/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/
// Every section of every portal, on BOTH shells, renders without a script error.
//
// 18-portals only proves each shell defines its namespace. It cannot see a section
// that throws when it renders: the mobile portal shells never loaded
// layer8m-table-realtime.js, so every mobile portal table died with "this._queryBody
// is not a function" while the shell itself loaded fine. Opening each section through
// the portal's own loadSection() makes its table fetch, which is where that surfaces.
// (It also covers a portal whose data files are missing from the repo, as vendor/ was.)

import { test, expect } from '../../fixtures/test';
import { ENV } from '../../fixtures/env';

const PORTALS: { key: string; ns: string }[] = [
    { key: 'ess', ns: 'ESS' },
    { key: 'customer', ns: 'CUST' },
    { key: 'vendor', ns: 'VNDR' },
    { key: 'partner', ns: 'PTNR' },
    { key: 'mgr', ns: 'MGR' },
    { key: 'projclient', ns: 'PRJC' }
];

test.describe('portal sections', () => {
    for (const mobile of [false, true]) {
        for (const portal of PORTALS) {
            test(`${mobile ? 'mobile' : 'desktop'} ${portal.key} portal opens every section without an error`,
                async ({ page, context, api }) => {
                    const errors: string[] = [];
                    page.on('pageerror', (e) => errors.push('PAGEERROR: ' + e.message));
                    page.on('console', (m) => {
                        // Resource 404s are a different concern (shell integrity covers scripts).
                        if (m.type() === 'error' && !/Failed to load resource/.test(m.text())) {
                            errors.push('CONSOLE: ' + m.text().split('\n')[0]);
                        }
                    });
                    await context.addInitScript(
                        ([t, u]) => {
                            sessionStorage.setItem('bearerToken', t as string);
                            sessionStorage.setItem('username', u as string);
                        },
                        [api.token, ENV.user]
                    );

                    await page.goto(`${mobile ? '/m' : ''}/${portal.key}.html`);
                    await page.waitForFunction(
                        (ns: string) => !!(window as unknown as Record<string, unknown>)[ns] &&
                            document.body.innerText.length > 200,
                        portal.ns, { timeout: 20000 }
                    );

                    const sections = await page.evaluate(
                        (ns: string) => Object.keys((window as any)[ns].sections), portal.ns);
                    expect(sections.length, `${portal.ns} declares no sections`).toBeGreaterThan(0);

                    for (const section of sections) {
                        await page.evaluate(([ns, key, mob]) => {
                            const w = window as any;
                            (mob ? w['Mobile' + ns] : w[ns]).loadSection(key);
                        }, [portal.ns, section, mobile] as any);
                        // The section's table fetch has finished when the network is idle.
                        await page.waitForLoadState('networkidle');
                    }

                    expect(errors, `${portal.key} (${mobile ? 'mobile' : 'desktop'}):\n  ${errors.join('\n  ')}`).toEqual([]);
                });
        }
    }
});

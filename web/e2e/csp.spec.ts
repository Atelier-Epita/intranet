import { expect, type Page, test } from '@playwright/test';
import { mockApi } from './fixtures';

declare global {
  interface Window {
    violations: string[];
  }
}

async function recordViolations(page: Page) {
  await page.addInitScript(() => {
    window.violations = [];
    document.addEventListener('securitypolicyviolation', (e) => {
      window.violations.push(`${e.effectiveDirective} ${e.blockedURI}`);
    });
  });
}

const violations = (page: Page) => page.evaluate(() => window.violations);

for (const path of ['/', '/events', '/recruitment', '/legal-notice', '/privacy']) {
  test(`${path} hydrates without breaking its content security policy`, async ({ page }) => {
    await recordViolations(page);
    await mockApi(page, { devLogin: true });
    const response = await page.goto(path);
    const policy = response?.headers()['content-security-policy'] ?? '';
    expect(policy).toMatch(/script-src 'self' 'sha256-/);
    expect(policy).not.toMatch(/script-src[^;]*'unsafe-/);
    expect(await response?.text()).not.toContain('nonce=');
    // The switch only works once React runs.
    const html = page.locator('html');
    const before = await html.getAttribute('data-theme');
    await expect(async () => {
      await page
        .getByRole('button', { name: /^Thème/ })
        .first()
        .click();
      expect(await html.getAttribute('data-theme')).not.toBe(before);
    }).toPass();
    expect(await violations(page)).toEqual([]);
  });
}

test('an inline script added to the page does not run', async ({ page }) => {
  await recordViolations(page);
  await mockApi(page);
  await page.goto('/privacy');
  await page.evaluate(() => {
    const script = document.createElement('script');
    script.textContent = 'window.injected = true';
    document.body.append(script);
  });
  expect(await page.evaluate(() => 'injected' in window)).toBe(false);
  expect(await violations(page)).toEqual(['script-src-elem inline']);
});

test('the login page works under the policy', async ({ page }) => {
  await recordViolations(page);
  await mockApi(page, { devLogin: true });
  // Through the browser: rendered by the server, it redirects when no API answers.
  await page.goto('/app');
  await expect(page.getByRole('heading', { name: "Connexion à l'intranet" })).toBeVisible();
  expect(await violations(page)).toEqual([]);
});

test('the member area starts without breaking the policy', async ({ page }) => {
  await recordViolations(page);
  await mockApi(page, { permissions: ['events.event.read', 'inventory.item.read'] });
  for (const path of ['/app', '/app/events', '/app/inventory']) {
    await page.goto(path);
    await expect(page.getByRole('navigation', { name: 'Modules' }).first()).toBeVisible();
    await page.waitForLoadState('networkidle');
    expect(await violations(page)).toEqual([]);
  }
});

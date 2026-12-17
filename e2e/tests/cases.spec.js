// @ts-check
const { test, expect } = require('@playwright/test');
const { login, visit } = require('./helpers');

test('başarısız durum kaydı son kaydedilen değere döner', async ({ page }) => {
  await login(page, 'admin');
  await visit(page, '/results');
  const field = page.locator('select[data-field="case"]').first();
  const saved = await field.inputValue() === 'new' ? 'confirmed' : 'new';
  await page.route('**/api/results/*/case', route => route.fulfill({
    status: 200, json: { success: true },
  }));
  await field.selectOption(saved);
  await expect(field).toHaveAttribute('data-saved', saved);
  await page.route('**/api/results/*/case', route => route.fulfill({
    status: 500, json: { error: 'test' },
  }));
  await field.selectOption('dismissed');
  await expect(field).toHaveValue(saved);
  await expect(field).toBeEnabled();
  await expect(field.locator('..').locator('.note-btn')).toBeEnabled();
});

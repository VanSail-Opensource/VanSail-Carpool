import assert from 'node:assert/strict'

export async function memberNavigationRecovery(scenario, size) {
  const fixture = 'subscription-audit.html?shell&mode=home&telegram&activity'
  for (const persistent of [false, true]) {
    await scenario(size, `telegram-route-recovery-${persistent ? 'persistent' : 'transient'}`, `${fixture}&stale-chunk${persistent ? '&persistent-chunk' : ''}`, async page => {
      const launch = page.url()
      let documents = 0
      page.on('framenavigated', frame => { if (frame === page.mainFrame()) documents++ })
      const notice = page.locator('.member-route-notice')
      const tabs = page.locator('.bottom-nav')
      const openSubscription = () => page.locator('.subscription-entrance button').tap()
      const retry = notice.getByRole('button', { name: 'Try again' })
      const reload = notice.getByRole('button', { name: 'Reload', exact: true })
      await openSubscription()
      await notice.getByRole('heading', { name: 'This page could not open' }).waitFor()
      assert.equal(await page.locator('.home-balance').isVisible(), true)
      assert.equal(await tabs.isVisible(), true)
      assert.equal(await reload.count(), 0)
      if (persistent) {
        await tabs.getByRole('button', { name: 'Explore' }).tap()
        await page.locator('.catalog-experience').waitFor()
        assert.equal(await notice.count(), 0)
        await tabs.getByRole('button', { name: 'Home' }).tap()
        await openSubscription()
      }
      await retry.tap()
      if (persistent) {
        await reload.waitFor()
        assert.equal(documents, 0)
        await reload.tap()
      }
      await page.getByRole('heading', { name: 'Accessible hosts' }).waitFor()
      assert.equal(page.url(), launch)
      assert.equal(documents, persistent ? 1 : 0)
      assert.equal(await page.evaluate(() => globalThis.sessionStorage.getItem('txc-member-route-recovery')), null)
      assert.equal(await page.locator('main.app-main').count(), 1)
    })
  }

  await scenario(size, 'telegram-primary-tabs-offline', `${fixture}&offline-tabs`, async page => {
    const launch = page.url()
    let documents = 0
    page.on('framenavigated', frame => { if (frame === page.mainFrame()) documents++ })
    await page.locator('.home-balance').waitFor()
    await page.context().setOffline(true)
    try {
      for (const [label, view] of [['Explore', '.catalog-experience'], ['Activity', '.page--activity'], ['Settings', '.settings-page'], ['Home', '.home-balance']]) {
        const tab = page.locator('.bottom-nav').getByRole('button', { name: label, exact: true })
        await tab.tap()
        await page.locator(view).waitFor()
        assert.equal(await tab.getAttribute('aria-current'), 'page')
        assert.equal(await page.locator('main.app-main').count(), 1)
      }
      assert.equal(documents, 0)
      assert.equal(page.url(), launch)
    } finally {
      await page.context().setOffline(false)
    }
  }, {
    offlineAssets: [
      '/node_modules/@nuxt/ui/dist/runtime/components/Slideover.vue',
      '/node_modules/@nuxt/ui/dist/runtime/components/Toast.vue',
      '/fonts/Geist-latin.woff2',
      '/fonts/NotoSansSC-variable.ttf',
    ],
  })
}

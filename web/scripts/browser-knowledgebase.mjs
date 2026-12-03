import assert from 'node:assert/strict'

const state = page => page.evaluate(() => {
  const { codes, reads, revocations, unexpected } = globalThis.__knowledgebaseAudit
  return { codes, reads, revocations, unexpected }
})
const grantClipboard = page => page.evaluate(() => Object.defineProperty(globalThis.navigator, 'clipboard', {
  configurable: true, value: { writeText: async value => { globalThis.__assistantCopy = value } },
}))
const copied = page => page.evaluate(() => globalThis.__assistantCopy)

export async function knowledgebaseScenarios(scenario, size) {
  for (const language of ['en', 'zh']) {
    const zh = language === 'zh'
    await scenario(size, 'ai-assisted-control-' + language, 'knowledgebase-audit.html' + (zh ? '?zh' : ''), async (page, capture) => {
      const screen = page.locator('.control-page')
      await screen.waitFor()
      await page.locator('.token-empty').waitFor()
      assert.equal(new globalThis.URL(page.url()).pathname, '/ai-assisted-control', 'old knowledgebase link must open AI assisted control')
      assert.equal(await screen.locator('h1').innerText(), zh ? 'AI 辅助控制' : 'AI assisted control')
      assert.equal(await screen.locator('.knowledge-prompt').count(), 1)
      assert.equal((await state(page)).codes, 0, 'visiting the page must not generate an OTP')
      await grantClipboard(page)
      await screen.locator('summary').click()
      const prompt = await page.locator('.prompt-text').inputValue()
      for (const token of [new globalThis.URL(page.url()).origin, '/exchange', 'Authorization: Bearer', '/docs/<slug>', '/renew']) assert.ok(prompt.includes(token))
      await page.getByRole('button', { name: zh ? '复制起始提示词' : 'Copy starter prompt' }).click()
      assert.equal(await copied(page), prompt)
      await screen.locator('summary').click()
      await capture('starter-and-pairing')
      await page.getByLabel(zh ? '助手名称（选填）' : 'Assistant name (optional)').fill('Trip helper')
      await page.getByRole('button', { name: zh ? '生成授权码' : 'Generate code' }).click()
      const field = page.locator('#control-code')
      await field.waitFor()
      const code = await field.inputValue()
      assert.ok(code)
      assert.ok(!prompt.includes(code))
      await page.getByRole('button', { name: zh ? '复制授权码' : 'Copy code' }).click()
      assert.equal(await copied(page), code)
      const stored = await page.evaluate(() => [...Object.values(globalThis.localStorage), ...Object.values(globalThis.sessionStorage)].join(' '))
      assert.ok(!stored.includes(code), 'OTP appeared in browser storage')
      await page.getByRole('button', { name: zh ? '更换授权码' : 'Replace code' }).click()
      await page.waitForFunction(old => globalThis.document.querySelector('#control-code')?.value && globalThis.document.querySelector('#control-code').value !== old, code)
      assert.equal(await page.evaluate(() => globalThis.__knowledgebaseAudit.exchange()), true)
      await page.getByRole('button', { name: zh ? '刷新令牌列表' : 'Refresh token list' }).click()
      const token = page.locator('.token-list li')
      await token.waitFor()
      assert.match(await token.innerText(), /Trip helper/)
      assert.equal(await token.locator('time').count(), 2)
      await capture('active-token')
      const revoke = token.getByRole('button', { name: zh ? '撤销 Trip helper 的访问权限' : 'Revoke access for Trip helper' })
      await page.evaluate(() => { globalThis.__knowledgebaseAudit.failRevoke = true })
      await revoke.click()
      await page.locator('.assistant-tokens [role="alert"]').waitFor()
      assert.equal(await token.count(), 1)
      await page.evaluate(() => { globalThis.__knowledgebaseAudit.failRevoke = false })
      await revoke.click()
      await page.locator('.token-empty').waitFor()
      assert.equal(await token.count(), 0)
      assert.deepEqual((await state(page)).unexpected, [])
    })
  }
  await scenario(size, 'ai-access-recovery', 'knowledgebase-audit.html?hold&fail-list&fail-code&populated&short-code', async (page, capture) => {
    await page.locator('.assistant-tokens [role="status"]').waitFor()
    await page.evaluate(() => globalThis.__knowledgebaseAudit.releaseReads())
    await page.locator('.assistant-tokens [role="alert"]').waitFor()
    assert.equal(await page.locator('.token-empty').count(), 0)
    await page.getByRole('button', { name: 'Generate code' }).click()
    await page.locator('.assistant-pairing [role="alert"]').waitFor()
    await capture('retry')
    await page.evaluate(() => {
      globalThis.__knowledgebaseAudit.failList = false
      globalThis.__knowledgebaseAudit.failCode = false
    })
    await page.getByRole('button', { name: 'Refresh token list' }).click()
    await page.locator('.token-list li').waitFor()
    assert.equal(await page.locator('.token-list time').count(), 3, 'renewed timestamp is missing')
    await page.getByRole('button', { name: 'Generate code' }).click()
    await page.locator('#control-code').waitFor()
    await page.getByText('This code has expired. Generate a new one to connect.').waitFor()
    assert.equal(await page.locator('#control-code').count(), 0)
    assert.deepEqual((await state(page)).unexpected, [])
  })
  await scenario(size, 'ai-access-new-member', 'knowledgebase-audit.html?mode=home&new-user', async page => {
    const button = page.locator('.knowledge-home button')
    await button.waitFor()
    if (size.name === 'desktop') {
      const label = page.locator('.side-rail a[href="/ai-assisted-control"] [data-slot="linkLabel"]')
      await label.waitFor()
      assert.equal(await label.evaluate(element => element.scrollWidth <= element.clientWidth + 1), true)
    }
    await button.focus()
    await button.press('Enter')
    await page.locator('.token-empty').waitFor()
    assert.equal((await state(page)).codes, 0)
    assert.deepEqual((await state(page)).unexpected, [])
  })
}

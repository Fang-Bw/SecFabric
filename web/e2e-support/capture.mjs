// A real tall viewport keeps fixed navigation anchored after a scrolled form.
export async function captureFullPage(page, path) {
  const viewport = page.viewportSize()
  try {
    const height = await page.evaluate(() => globalThis.document.documentElement.scrollHeight)
    if (viewport) await page.setViewportSize({ ...viewport, height })
    await page.evaluate(() => globalThis.scrollTo({ top: 0, behavior: 'instant' }))
    await page.screenshot({ path, animations: 'disabled' })
  } finally {
    if (viewport) await page.setViewportSize(viewport)
  }
}

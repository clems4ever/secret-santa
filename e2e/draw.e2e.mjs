// End-to-end check of the draw through the real UI and dev server: several
// people join, every one of them unwraps their match in their own browser,
// and the matches must form one valid gift loop. Then the organizer redraws.
//
// Usage: npm test   (builds nothing; expects ../frontend/dist to exist)
import assert from 'node:assert/strict'
import { spawn, execFileSync } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { chromium, devices } from 'playwright'

const root = resolve(import.meta.dirname, '..')
const port = 18080 + Math.floor(Math.random() * 1000)
const base = `http://127.0.0.1:${port}`
const shots = process.env.SCREENSHOTS

// --- start the dev server -------------------------------------------------
const bin = join(mkdtempSync(join(tmpdir(), 'santa-e2e-')), 'devserver')
execFileSync('go', ['build', '-o', bin, './cmd/devserver'], { cwd: join(root, 'backend'), stdio: 'inherit' })
const server = spawn(bin, [], {
  env: { ...process.env, ADDR: `127.0.0.1:${port}`, STATIC_DIR: join(root, 'frontend', 'dist'), DATA_FILE: '' },
  stdio: 'inherit',
})
for (let i = 0; ; i++) {
  try {
    if ((await fetch(`${base}/healthz`)).ok) break
  } catch {}
  if (i > 100) throw new Error('server did not start')
  await new Promise((r) => setTimeout(r, 100))
}

const browser = await chromium.launch()
const failures = []
// The one expected failed request: members polling a group after the
// organizer deleted it get a 404 for that group.
let deletedGroupUrl = null
// Other members are shown as first name + last-name initial.
const short = (full) => full.replace(/^(\S+).*\s(\S)\S*$/, '$1 $2.')
async function signIn(name, mobile = false) {
  const ctx = await browser.newContext(mobile ? devices['iPhone 13'] : { viewport: { width: 1280, height: 860 } })
  const page = await ctx.newPage()
  page.on('pageerror', (e) => failures.push(`${name}: ${e.message}`))
  // Browser console warnings and errors fail the run too.
  page.on('console', (msg) => {
    if (msg.type() !== 'error' && msg.type() !== 'warning') return
    const url = msg.location().url
    if (deletedGroupUrl && url.endsWith(deletedGroupUrl) && msg.text().includes('404')) return
    failures.push(`${name}: console.${msg.type()}: ${msg.text()} (${url})`)
  })
  await page.goto(base)
  await page.getByRole('link', { name: /continue with google/i }).click()
  await page.getByText(name, { exact: true }).click()
  await page.getByText('Your Secret Santas').waitFor()
  return page
}

async function unwrap(page) {
  await page.reload()
  await page.getByRole('button', { name: /unwrap my match/i }).click()
  return (await page.getByTestId('giftee-name').textContent()).trim()
}

function checkLoop(matches, people) {
  const givers = Object.keys(matches).sort()
  assert.deepEqual(givers, [...people].sort(), 'everyone has a match')
  const toFull = Object.fromEntries(people.map((p) => [short(p), p]))
  for (const [giver, shown] of Object.entries(matches)) {
    assert.ok(toFull[shown], `${giver}'s match "${shown}" is shown as first name + initial`)
    matches[giver] = toFull[shown]
  }
  assert.deepEqual(Object.values(matches).sort(), [...people].sort(), 'everyone receives exactly once')
  for (const [giver, receiver] of Object.entries(matches)) assert.notEqual(giver, receiver, `${giver} drew themselves`)
  let cur = people[0]
  for (let i = 0; i < people.length; i++) cur = matches[cur]
  assert.equal(cur, people[0], 'one single loop')
  const seen = new Set()
  cur = people[0]
  do {
    seen.add(cur)
    cur = matches[cur]
  } while (cur !== people[0])
  assert.equal(seen.size, people.length, 'loop includes everybody')
}

try {
  const people = ['Alice Martin', 'Bob Chen', 'Carla Gómez', 'David Okafor', 'Emma Schmidt']
  const pages = { 'Alice Martin': await signIn('Alice Martin') }

  // Alice creates the group.
  const alice = pages['Alice Martin']
  await alice.getByRole('button', { name: /new group/i }).first().click()
  await alice.getByLabel('Title').fill('E2E exchange')
  // Pick the last selectable day shown in the date picker.
  await alice.getByLabel('Event date').click()
  await alice.locator('.mantine-DatePickerInput-day:not([data-disabled]):not([data-outside])').last().click()
  if (shots) await alice.screenshot({ path: `${shots}/create-with-date.png` })
  await alice.getByRole('button', { name: 'Create group' }).click()
  const link = await alice.getByLabel('Invite link').inputValue()

  // Everyone else joins through the link (Bob on a phone).
  for (const name of people.slice(1)) {
    const page = await signIn(name, name === 'Bob Chen')
    await page.goto(link)
    await page.getByRole('button', { name: 'Join group' }).click()
    await page.getByText("You're in!", { exact: true }).waitFor()
    assert.match(await page.getByTestId('event-date').textContent(), /\d{4}/, `${name} sees the event date`)
    pages[name] = page
  }

  // Farid joins too, then the organizer drops him before the draw.
  const faridEarly = await signIn('Farid Haddad')
  await faridEarly.goto(link)
  await faridEarly.getByRole('button', { name: 'Join group' }).click()
  await faridEarly.getByText("You're in!", { exact: true }).waitFor()
  await alice.reload()
  await alice.getByRole('button', { name: 'Remove Farid H.' }).click()
  const removeDialog = alice.getByRole('dialog', { name: 'Remove Farid H.?' })
  if (shots) {
    await alice.waitForTimeout(400)
    await alice.screenshot({ path: `${shots}/remove-dialog.png` })
  }
  await removeDialog.getByRole('button', { name: 'Remove' }).click()
  await alice.getByText('Farid H. was removed from the group.').waitFor()
  await faridEarly.reload()
  await faridEarly.getByRole('button', { name: 'Join group' }).waitFor()
  await faridEarly.context().close()

  // Draw with confirmation.
  await alice.reload()
  await alice.getByRole('button', { name: /draw names/i }).click()
  await alice.getByRole('dialog').getByRole('button', { name: 'Draw names' }).click()
  await alice.getByText('Names have been drawn!').waitFor()

  let previous = null
  for (let round = 0; round < 4; round++) {
    const matches = {}
    for (const name of people) matches[name] = await unwrap(pages[name])
    checkLoop(matches, people)

    // The organizer's table must agree with what every member saw.
    await alice.getByRole('button', { name: /view all matches/i }).click()
    const table = alice.getByRole('table', { name: 'All matches' })
    await table.waitFor()
    if (round === 0 && shots) {
      await alice.waitForTimeout(400)
      await alice.screenshot({ path: `${shots}/matches-table.png` })
    }
    const rows = await table.locator('tbody tr').evaluateAll((trs) =>
      trs.map((tr) => [...tr.querySelectorAll('td')].map((td) => td.innerText.trim().split('\n').pop())),
    )
    const fromTable = Object.fromEntries(rows.map(([giver, , receiver]) => [giver, receiver]))
    const expected = Object.fromEntries(Object.entries(matches).map(([g, r]) => [short(g), short(r)]))
    assert.deepEqual(fromTable, expected, 'organizer table matches what each member sees')
    await alice.getByRole('dialog').getByRole('button', { name: 'Close' }).click()
    await alice.getByRole('dialog').waitFor({ state: 'detached' })
    if (round === 0) {
      const text = await pages['Bob Chen'].locator('body').innerText()
      for (const last of ['Martin', 'Gómez', 'Okafor', 'Schmidt']) assert.ok(!text.includes(last), `Bob's page shows "${last}"`)
    }
    if (previous) assert.notDeepEqual(matches, previous, 'redraw changed the matches')
    console.log(`round ${round}:`, Object.entries(matches).map(([g, r]) => `${g.split(' ')[0]}→${r.split(' ')[0]}`).join(', '))
    previous = matches
    if (round === 3) break

    // Redraw: cancelling first must change nothing, then confirm.
    await alice.getByRole('button', { name: /redraw names/i }).click()
    const dialog = alice.getByRole('dialog', { name: 'Redraw names?' })
    await dialog.waitFor()
    if (round === 0 && shots) {
      await alice.waitForTimeout(400)
      await alice.screenshot({ path: `${shots}/redraw-dialog.png` })
    }
    await dialog.getByRole('button', { name: 'Cancel' }).click()
    assert.equal(await unwrap(alice), short(matches['Alice Martin']), 'cancel keeps the match')
    await alice.getByRole('button', { name: /redraw names/i }).click()
    await alice.getByRole('dialog', { name: 'Redraw names?' }).getByRole('button', { name: 'Redraw' }).click()
    await alice.getByText('Names redrawn! Everyone has a new match.').waitFor()

    // Bob still has the page open and is told about it.
    await pages['Bob Chen'].getByText('Names were redrawn').waitFor({ timeout: 15000 })
    if (round === 0 && shots) await pages['Bob Chen'].screenshot({ path: `${shots}/redrawn-member.png` })
  }

  // Latecomers can't join after the draw.
  const farid = await signIn('Farid Haddad')
  await farid.goto(link)
  await farid.getByText('Names already drawn').waitFor()
  assert.equal(await farid.getByRole('button', { name: 'Join group' }).count(), 0)
  // …and the language switch translates the page in place.
  await farid.getByRole('button', { name: 'Account menu' }).click()
  await farid.getByRole('menuitem', { name: 'Français' }).click()
  await farid.getByText('Tirage déjà effectué').waitFor()
  if (shots) await farid.screenshot({ path: `${shots}/french.png` })

  // The organizer deletes the group (after the draw); members lose it.
  await alice.getByRole('button', { name: /delete group/i }).last().click()
  const del = alice.getByRole('dialog', { name: 'Delete group?' })
  await del.getByText(/permanently deleted for all 5 members/).waitFor()
  deletedGroupUrl = `/api/projects/${new URL(link).pathname.split('/').pop()}`
  await del.getByRole('button', { name: 'Delete' }).click()
  await alice.getByText('Your Secret Santas').waitFor()
  assert.equal(await alice.getByText('E2E exchange').count(), 0, 'group gone from organizer list')
  await pages['Bob Chen'].getByText("This group doesn't exist or has been deleted.").waitFor({ timeout: 15000 })
  await pages['Carla Gómez'].goto(base)
  await pages['Carla Gómez'].getByText('Your Secret Santas').waitFor()
  assert.equal(await pages['Carla Gómez'].getByText('E2E exchange').count(), 0, 'group gone for members')

  assert.deepEqual(failures, [], 'no page errors or console warnings')
  console.log('✔ draw e2e passed')
} finally {
  await browser.close()
  server.kill()
}

import assert from 'node:assert/strict'
import test from 'node:test'
import { approved } from './review.mjs'

const start = '2026-01-01T00:00:00Z'
const run = { head_sha: 'current', created_at: start }
const owner = { login: 'ivanmarfin', id: 46702453 }
function comment(body, seconds, user = owner) {
  const date = new Date(Date.parse(start) + seconds * 1000).toISOString()
  return { body, user, created_at: date, updated_at: date }
}
const ok = comment('/approve', 5)
const revoke = comment('/revoke', 10)
for (const [name, comments, expected] of [
  ['empty', [], false],
  ['owner', [ok], true],
  ['other user', [comment('/approve', 4, { login: 'other', id: 1 })], false],
  ['reused login', [comment('/approve', 4, { ...owner, id: 1 })], false],
  ['previous push', [comment('/approve', -1)], false],
  ['ambiguous timestamp', [comment('/approve', 0)], false],
  ['quote', [comment('> /approve', 4)], false],
  ['extra text', [comment('/approve please', 3)], false],
  ['whitespace', [comment(' /approve\n', 3)], true],
  ['edited', [{ ...ok, updated_at: revoke.created_at }], false],
  ['revoked', [ok, revoke], false],
  ['unrelated', [ok, comment('hello', 7)], true],
  ['again', [ok, revoke, comment('/approve', 15)], true],
]) test(name, () => assert.equal(approved(comments, run, 'current'), expected))

test('run no longer matches PR head', () =>
  assert.equal(approved([ok], run, 'new'), false))

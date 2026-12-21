import assert from 'node:assert/strict'
import test from 'node:test'
import { approved } from './review.mjs'

const owner = { login: 'ivanmarfin', id: 46702453 }
const ok = { user: owner, state: 'APPROVED', commit_id: 'head' }

for (const [name, reviews, expected] of [
  ['missing', [], false],
  ['native approval', [ok], true],
  ['foreign user', [{...ok, user: {login:'other', id:1}}], false],
  ['reused login', [{...ok, user: {...owner, id:1}}], false],
  ['old SHA', [{...ok, commit_id:'old'}], false],
  ['comment command', [{...ok, state:'COMMENTED', body:'/approve'}], false],
  ['dismissed', [{...ok, state:'DISMISSED'}], false],
  ['changes requested', [ok,{...ok,state:'CHANGES_REQUESTED'}], false],
  ['comment after review', [ok,{...ok,state:'COMMENTED'}], true],
  ['approved again', [{...ok,state:'CHANGES_REQUESTED'},ok], true],
]) test(name, () => assert.equal(approved(reviews, 'head'), expected))

test('never accept missing SHA', () => assert.equal(approved([ok], null), false))

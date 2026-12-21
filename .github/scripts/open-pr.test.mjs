import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const workflow = readFileSync(new URL('../workflows/open-pr.yml', import.meta.url), 'utf8')
const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor
const execute = new AsyncFunction('github', 'context', 'core', workflow.split('script: |')[1])

for (const mode of ['existing', 'assigned by CODEOWNERS', 'unassigned', 'concurrent assignment']) {
  test(mode, async () => {
    const existing = mode === 'existing'
    let assigned = mode === 'assigned by CODEOWNERS'
    const requests = []
    const pulls = {
      list: async ({head,base}) => {
        assert.equal(head,'ivanmarfin:codex/example')
        assert.equal(base,'main')
        return {data: existing ? [{number:4}] : []}
      },
      create: async input => {
        requests.push(input.title)
        assert.equal(input.head,'codex/example')
        assert.equal(input.base,'main')
        return {data:{number:4}}
      },
      listRequestedReviewers: async () => ({data:{users:assigned ? [{login:'ivanmarfin'}] : []}}),
      requestReviewers: async ({pull_number, reviewers}) => {
        assert.equal(pull_number,4)
        requests.push(...reviewers)
        if (mode === 'concurrent assignment') {
          assigned = true
          throw Object.assign(new Error('Already requested'), {status:422})
        }
      }
    }
    const context = {repo:{owner:'ivanmarfin',repo:'todo-app'}, ref:'refs/heads/codex/example',
      payload:{head_commit:{message:'Example PR\n\nDetails'}}}
    await execute({rest:{pulls}},context,{info:()=>{}})
    assert.deepEqual(requests,existing ? [] : mode === 'assigned by CODEOWNERS'
      ? ['Example PR'] : ['Example PR','ivanmarfin'])
  })
}

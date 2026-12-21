import assert from 'node:assert/strict'
import test from 'node:test'
import {approved} from './review.mjs'

const ok={user:{login:'ivanmarfin'},state:'APPROVED',commit_id:'head'}
for(const [name,reviews,want] of [
 ['empty',[],false],
 ['other user',[{...ok,user:{login:'someone'}}],false],
 ['old commit',[{...ok,commit_id:'old'}],false],
 ['current approval',[ok],true],
 ['comment after approval',[ok,{...ok,state:'COMMENTED'}],true],
 ['requested changes',[ok,{...ok,state:'CHANGES_REQUESTED'}],false],
 ['dismissed',[{...ok,state:'DISMISSED'}],false],
 ['reapproval',[{...ok,state:'CHANGES_REQUESTED'},ok],true],
]) test(name,()=>assert.equal(approved(reviews,'head'),want))

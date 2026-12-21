// GitHub returns issue comments in ascending ID order. Use the original
// run creation time, not the time of the latest attempt or a Git author date.
export function approved(comments, run, head) {
  if (!head || run.head_sha !== head) return false
  const decision = comments.findLast(({ user, body, created_at, updated_at }) =>
    user?.id === 46702453 && user.login === 'ivanmarfin' &&
    created_at === updated_at && Date.parse(created_at) > Date.parse(run.created_at) &&
    ['/approve', '/revoke'].includes(body?.trim())
  )
  return decision?.body.trim() === '/approve'
}

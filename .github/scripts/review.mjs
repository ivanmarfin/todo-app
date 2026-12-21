export function approved(reviews, head) {
  if (!head) return false
  const decision = reviews.findLast(({ user, state }) =>
    user?.id === 46702453 && user.login === 'ivanmarfin' &&
    ['APPROVED', 'CHANGES_REQUESTED', 'DISMISSED'].includes(state)
  )
  return decision?.state === 'APPROVED' && decision.commit_id === head
}

export function approved(reviews, head) {
  const decision = reviews.findLast(
    (review) => review.user?.login === "ivanmarfin" &&
      ["APPROVED", "CHANGES_REQUESTED", "DISMISSED"].includes(review.state),
  );
  return decision?.state === "APPROVED" && decision.commit_id === head;
}

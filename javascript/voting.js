function initVoting() {
  $(document).off("click.voting", ".vote-btn.upvote");
  $(document).off("click.voting", ".vote-btn.downvote");
  $(document).on("click.voting", ".vote-btn.upvote", handleUpvote);
  $(document).on("click.voting", ".vote-btn.downvote", handleDownvote);
  loadVoteCounts();
}

function loadVoteCounts() {
  // Load the likes and dislikes
  document.querySelectorAll(".vote-group").forEach(function (group) {
    updateVoteCounts(group);
  });
}

function updateVoteCounts(group) {
  var postID = group.getAttribute("data-post-id");
  if (!postID) return;

  Promise.all([
    fetch("/like?post_id=" + postID).then((response) => response.json()),
    fetch("/dislike?post_id=" + postID).then((response) => response.json()),
  ])
    .then(([likeData, dislikeData]) => {
      var likeCount = group.querySelector(".like-count");
      var dislikeCount = group.querySelector(".dislike-count");
      if (likeCount) likeCount.textContent = likeData.count;
      if (dislikeCount) dislikeCount.textContent = dislikeData.count;
    })
    .catch((err) => console.error("Error loading vote counts:", err));
}

function handleUpvote() {
  var group = $(this).closest(".vote-group");
  var postID = group.data("post-id");
  if (group.data("voteLocked")) return;
  group.data("voteLocked", true);

  // Toggle state and update count
  var wasVoted = $(this).hasClass("voted");
  group.find(".vote-btn").removeClass("voted");
  if (!wasVoted) $(this).addClass("voted");

  fetch("/like?post_id=" + postID, {
    method: "POST",
    headers: { 'X-Tab-Id': typeof getTabId === 'function' ? getTabId() : sessionStorage.getItem('tab_id') }
  })
    .then((response) => response.json())
    .then(() => {
      updateVoteCounts(group[0]);
    })
    .catch((err) => console.error("Error liking post:", err));
  setTimeout(function () {
    group.data("voteLocked", false);
  }, 250);
}

// similar to handleUpvote but for downvote
function handleDownvote() {
  var group = $(this).closest(".vote-group");
  var postID = group.data("post-id");
  if (group.data("voteLocked")) return;
  group.data("voteLocked", true);

  var wasVoted = $(this).hasClass("voted");
  group.find(".vote-btn").removeClass("voted");
  if (!wasVoted) $(this).addClass("voted");

  fetch("/dislike?post_id=" + postID, {
    method: "POST",
    headers: { 'X-Tab-Id': typeof getTabId === 'function' ? getTabId() : sessionStorage.getItem('tab_id') }
  })
    .then((response) => response.json())
    .then(() => {
      updateVoteCounts(group[0]);
    })
    .catch((err) => console.error("Error disliking post:", err));
  setTimeout(function () {
    group.data("voteLocked", false);
  }, 250);
}

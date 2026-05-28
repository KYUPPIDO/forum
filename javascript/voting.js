function initVoting() {
  $(document).off("click.voting", ".vote-btn.upvote");
  $(document).off("click.voting", ".vote-btn.downvote");
  $(document).on("click.voting", ".vote-btn.upvote", handleUpvote);
  $(document).on("click.voting", ".vote-btn.downvote", handleDownvote);
  loadVoteCounts();
}

function loadVoteCounts() {
  // Load like counts for all posts
  document.querySelectorAll(".vote-group").forEach(function (group) {
    var postID = group.getAttribute("data-post-id");
    if (postID) {
      // Fetch like count
      fetch("/like?post_id=" + postID)
        .then((response) => response.json())
        .then((data) => {
          group.querySelector(".vote-count").textContent = data.count;
        })
        .catch((err) => console.error("Error loading like count:", err));
    }
  });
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
  })
    // waits for the response
    .then((response) => response.json())
    .then((data) => {
      group.find(".vote-count").text(data.count);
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
  })
    .then((response) => response.json())
    .then((data) => {
      group.find(".vote-count").text(data.count);
    })
    .catch((err) => console.error("Error disliking post:", err));
  setTimeout(function () {
    group.data("voteLocked", false);
  }, 250);
}

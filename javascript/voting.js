function initVoting() {
    $(document).on("click", ".vote-btn.upvote", handleUpvote);
    $(document).on("click", ".vote-btn.downvote", handleDownvote);
}

function handleUpvote() {
    var group = $(this).closest('.vote-group');
    var wasVoted = $(this).hasClass('voted');
    group.find('.vote-btn').removeClass('voted');
    if (!wasVoted) $(this).addClass('voted');
}

function handleDownvote() {
    var group = $(this).closest('.vote-group');
    var wasVoted = $(this).hasClass('voted');
    group.find('.vote-btn').removeClass('voted');
    if (!wasVoted) $(this).addClass('voted');
}
function initVoting() {
    $(document).on("click", ".vote-btn.upvote", handleUpvote);
    $(document).on("click", ".vote-btn.downvote", handleDownvote);
}

function handleUpvote() {
    var group = $(this).closest('.vote-group');
    var postID = group.data('post-id');
    var userID = localStorage.getItem('user_id');
    
    
    var wasVoted = $(this).hasClass('voted');
    group.find('.vote-btn').removeClass('voted');
    if (!wasVoted) $(this).addClass('voted');
    
    // Send like request
    fetch('/like?post_id=' + postID + '&user_id=' + userID, {
        method: 'POST'
    })
    .then(response => response.json())
    .then(data => {
        // Update vote count
        group.find('.vote-count').text(data.count);
    })
    .catch(err => console.error('Error liking post:', err));
}

function handleDownvote() {
    var group = $(this).closest('.vote-group');
    var postID = group.data('post-id');
    var userID = localStorage.getItem('user_id');
    
    
    var wasVoted = $(this).hasClass('voted');
    group.find('.vote-btn').removeClass('voted');
    if (!wasVoted) $(this).addClass('voted');
    
    // Send dislike request
    fetch('/dislike?post_id=' + postID + '&user_id=' + userID, {
        method: 'POST'
    })
    .then(response => response.json())
    .then(data => {
        // Update vote count
        group.find('.vote-count').text(data.count);
    })
    .catch(err => console.error('Error disliking post:', err));
}
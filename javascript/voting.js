function initVoting() {
    $(document).on("click", ".vote-btn.upvote", handleUpvote);
    $(document).on("click", ".vote-btn.downvote", handleDownvote);
    loadVoteCounts();
}

function loadVoteCounts() {
    // Load like and dislike counts for all posts
    document.querySelectorAll('.vote-group').forEach(function(group) {
        var postID = group.getAttribute('data-post-id');
        if (postID) {
            // Fetch like count
            fetch('/like?post_id=' + postID)
                .then(response => response.json())
                .then(data => {
                    group.querySelector('.vote-count').textContent = data.count;
                })
                .catch(err => console.error('Error loading like count:', err));
        }
    });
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
function initComments() {
    $(".comments-toggle-btn").click(toggleComments);
}

function toggleComments() {
    var section = $(this).closest('.comments-section');
    section.toggleClass('open');
    var isOpen = section.hasClass('open');
    var count = section.find('.comment').length;
    $(this).html(
        (isOpen
            ? '<img src="icon/comment.svg" alt="Comments" class="vote-icon"> Hide Comments (' + count + ')'
            : '<img src="icon/comment.svg" alt="Comments" class="vote-icon"> Show Comments (' + count + ')'
        )
    );
}
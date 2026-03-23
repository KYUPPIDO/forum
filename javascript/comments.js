function initComments() {
    $(document)
        .off('click.comments', '.comments-toggle-btn')
        .on('click.comments', '.comments-toggle-btn', toggleComments);
}

function toggleComments() {
    var section = $(this).closest('.post').find('.comments-section').first();
    if (!section.length) return;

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
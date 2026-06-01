// Hide comment input for non-logged users
function isUserLoggedIn() {
    return document.cookie.split(';').some((c) => c.trim().startsWith('session='));
}

$(document).ready(function () {
    if (!isUserLoggedIn()) {
        // Hide all comment input zones
        $(document).on('DOMNodeInserted', function (e) {
            $(e.target).find('.add-comment.logged-in-only').remove();
        });
        // Remove already rendered ones
        $('.add-comment.logged-in-only').remove();
    }
});

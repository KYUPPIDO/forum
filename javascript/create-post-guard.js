// Auth utility: check if user is logged in (by cookie)
function isUserLoggedIn() {
    // Example: check for a session cookie (adapt if your cookie name is different)
    return document.cookie.split(';').some((c) => c.trim().startsWith('session='));
}

// Enhance Create Post button behavior for logged-out users
$(document).ready(function() {
    var $createBtn = $(".filter-bar .btn-login");
    if ($createBtn.length) {
        if (!isUserLoggedIn()) {
            $createBtn.addClass("btn-disabled").attr("disabled", true);
            $createBtn.css({
                'background': '#ccc',
                'color': '#888',
                'cursor': 'not-allowed',
                'pointer-events': 'auto' // allow click
            });
            $createBtn.off('click').on('click', function(e) {
                e.preventDefault();
                // Open login modal
                $("#login-modal-toggle").prop("checked", true);
            });
        }
    }
});

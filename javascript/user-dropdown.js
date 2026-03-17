function initDropdown() {
    $("#user-menu-btn").click(toggleUserDropdown);
    $(document).click(closeUserDropdown);
}

function toggleUserDropdown(e) {
    e.stopPropagation();
    $("#user-dropdown").toggle();
}

function closeUserDropdown() {
    $("#user-dropdown").hide();
}
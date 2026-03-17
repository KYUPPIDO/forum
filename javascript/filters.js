function initFilters() {
    $(".filter-pill").click(handleFilterPill);
    $(".category-link").click(handleCategoryLink);
}

function handleFilterPill() {
    $(".filter-pill").removeClass('active');
    $(this).addClass('active');
}

function handleCategoryLink(e) {
    e.preventDefault();
    $(".category-link").removeClass('active');
    $(this).addClass('active');
}
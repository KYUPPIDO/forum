// Initialize all modules when DOM is ready
$(document).ready(function() {
    // Initialize theme module
    if (typeof initTheme === 'function') initTheme();
    
    // Initialize comments module
    if (typeof initComments === 'function') initComments();
    
    // Initialize dropdown module
    if (typeof initDropdown === 'function') initDropdown();
    
    // Initialize voting module
    if (typeof initVoting === 'function') initVoting();
    
    // Initialize filters module
    if (typeof initFilters === 'function') initFilters();
    
    // Initialize auth module
    if (typeof initAuth === 'function') initAuth();

    // Dynamically inject tab_id into all POST forms
    $(document).on('submit', 'form', function(e) {
        if ($(this).attr('method') && $(this).attr('method').toUpperCase() === 'POST') {
            var tabId = typeof getTabId === 'function' ? getTabId() : sessionStorage.getItem('tab_id');
            if ($(this).find('input[name="tab_id"]').length === 0) {
                $(this).append('<input type="hidden" name="tab_id" value="' + tabId + '">');
            } else {
                $(this).find('input[name="tab_id"]').val(tabId);
            }
        }
    });

    // Append tab_id to logout links
    $(document).on('click', '.logout-link', function(e) {
        var tabId = typeof getTabId === 'function' ? getTabId() : sessionStorage.getItem('tab_id');
        var href = $(this).attr('href');
        if (href.indexOf('tab_id=') === -1) {
            $(this).attr('href', href + (href.indexOf('?') !== -1 ? '&' : '?') + 'tab_id=' + tabId);
        }
    });
});
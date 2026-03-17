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
});
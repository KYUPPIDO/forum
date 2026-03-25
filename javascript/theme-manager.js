$(document).ready(function() {
    const $themeCards = $('.theme-option-card');
    const $doc = $(document.documentElement);
    const themes = ['dark', 'lush']; // List of extra themes

    function updateActiveCard() {
        const current = localStorage.getItem('theme') || 'light';
        $themeCards.each(function() {
            const $card = $(this);
            $card.toggleClass('active', $card.data('theme') === current);
        });
    }

    // Apply saved theme on load (handled by head script)
    updateActiveCard();

    $themeCards.on('mouseenter', function() {
        const previewTheme = $(this).data('theme');
        $doc.removeClass(themes.join(' '));
        if (previewTheme !== 'light') {
            $doc.addClass(previewTheme);
        }
    });

    $themeCards.on('mouseleave', function() {
        const originalTheme = localStorage.getItem('theme') || 'light';
        $doc.removeClass(themes.join(' '));
        if (originalTheme !== 'light') {
            $doc.addClass(originalTheme);
        }
    });

    $themeCards.on('click', function() {
        const selectedTheme = $(this).data('theme');
        localStorage.setItem('theme', selectedTheme);
        updateActiveCard();
        
        $doc.removeClass(themes.join(' '));
        if (selectedTheme !== 'light') {
            $doc.addClass(selectedTheme);
        }
    });
});

var themeAnimating = false;

// Restore theme from localStorage on page load
document.addEventListener('DOMContentLoaded', function() {
    var savedTheme = localStorage.getItem('theme');
    if (savedTheme === 'dark') {
        document.body.classList.add('dark');
    } else {
        document.body.classList.remove('dark');
    }
});

function initTheme() {
    $(".theme-button").click(playThemeAnim);
    $(".theme-text").click(playThemeAnim);
}

function playThemeAnim() {
    if (themeAnimating) return;
    themeAnimating = true;

    var btn = document.querySelector('.theme-button');
    var textEl = document.querySelector('.theme-text');

    // Step 1: Fade out text
    anime({
        targets: textEl,
        opacity: 0,
        duration: 200,
        easing: 'easeInOutCubic',
        complete: function() {
            // Step 2: Shrink button to thin bar
            anime({
                targets: btn,
                height: 10,
                width: 120,
                backgroundColor: '#D3D3D3',
                border: '0',
                borderRadius: 100,
                duration: 800,
                easing: 'easeInOutCubic',
                complete: function() {
                    // Step 3: Shrink bar to nothing
                    anime({
                        targets: btn,
                        width: 0,
                        duration: 800,
                        easing: 'easeInOutCubic',
                        complete: function() {
                            // Toggle theme
                            document.body.classList.toggle('dark');
                            var isDark = document.body.classList.contains('dark');
                            // Save theme state to localStorage
                            localStorage.setItem('theme', isDark ? 'dark' : 'light');
                            textEl.innerHTML = isDark ? '&#9788; Light' : '&#9789; Dark';
                            textEl.style.opacity = '0';

                            // Prepare bar at 0 width for regrowth
                            btn.style.width = '0px';
                            btn.style.height = '10px';
                            btn.style.overflow = 'hidden';

                            // Create letter spans inside the button
                            var word = isDark ? 'LIGHT' : 'DARK';
                            var letters = word.split('');
                            var spans = [];
                            letters.forEach(function(ch) {
                                var span = document.createElement('span');
                                span.textContent = ch;
                                span.style.cssText = 'display:inline-block;color:#fff;font-weight:700;font-size:0.82rem;transform:scale(0);opacity:0;letter-spacing:1px;';
                                btn.appendChild(span);
                                spans.push(span);
                            });

                            // Step 4: Grow bar from 0 to 120px
                            anime({
                                targets: btn,
                                width: 120,
                                duration: 800,
                                easing: 'easeInOutCubic'
                            });

                            // Letters pop in one by one during bar growth
                            var perLetterDelay = Math.floor(600 / letters.length);
                            var lettersAnimated = 0;
                            spans.forEach(function(span, idx) {
                                anime({
                                    targets: span,
                                    scale: [0, 0.45],
                                    opacity: [0, 1],
                                    delay: 100 + idx * perLetterDelay,
                                    duration: 250,
                                    easing: 'easeOutBack',
                                    complete: function() {
                                        lettersAnimated++;
                                        if (lettersAnimated === spans.length) {
                                            // Step 5: Expand bar back to button height
                                            var accent = getComputedStyle(document.documentElement).getPropertyValue('--accent').trim();
                                            anime({
                                                targets: btn,
                                                height: 34,
                                                borderRadius: 20,
                                                backgroundColor: accent,
                                                duration: 600,
                                                easing: 'easeInOutCubic'
                                            });

                                            // Simultaneously scale letters up
                                            var lettersScaled = 0;
                                            spans.forEach(function(span2, idx2) {
                                                anime({
                                                    targets: span2,
                                                    scale: [0.45, 1],
                                                    duration: 600,
                                                    easing: 'easeInOutCubic',
                                                    complete: function() {
                                                        lettersScaled++;
                                                        if (lettersScaled === spans.length) {
                                                            // Step 6: Quick crossfade
                                                            var lettersFaded = 0;
                                                            spans.forEach(function(span3) {
                                                                anime({
                                                                    targets: span3,
                                                                    opacity: 0,
                                                                    duration: 150,
                                                                    easing: 'linear',
                                                                    complete: function() {
                                                                        lettersFaded++;
                                                                        if (lettersFaded === spans.length) {
                                                                            spans.forEach(function(s) { s.remove(); });
                                                                            btn.removeAttribute('style');
                                                                            anime({
                                                                                targets: textEl,
                                                                                opacity: [0, 1],
                                                                                duration: 250,
                                                                                easing: 'easeInOutCubic',
                                                                                complete: function() {
                                                                                    textEl.removeAttribute('style');
                                                                                    themeAnimating = false;
                                                                                }
                                                                            });
                                                                        }
                                                                    }
                                                                });
                                                            });
                                                        }
                                                    }
                                                });
                                            });
                                        }
                                    }
                                });
                            });
                        }
                    });
                }
            });
        }
    });
}

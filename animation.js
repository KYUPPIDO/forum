var themeAnimating = false;

$(".theme-button").click(playThemeAnim);
$(".theme-text").click(playThemeAnim);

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

              // Letters pop in one by one during bar growth (manual stagger for anime.js 2.x)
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
                      // Step 5: Expand bar back to button height, color back to accent
                      var accent = getComputedStyle(document.documentElement).getPropertyValue('--accent').trim();
                      anime({
                        targets: btn,
                        height: 34,
                        borderRadius: 20,
                        backgroundColor: accent,
                        duration: 600,
                        easing: 'easeInOutCubic'
                      });

                      // Simultaneously scale letters up to full size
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
                              // Step 6: Quick crossfade — hide letter spans, show real text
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

// ===== COMMENT TOGGLE =====
$(".comments-toggle-btn").click(function() {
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
});

// ===== USER DROPDOWN =====
$("#user-menu-btn").click(function(e) {
  e.stopPropagation();
  $("#user-dropdown").toggle();
});
$(document).click(function() {
  $("#user-dropdown").hide();
});

// ===== VOTE BUTTONS =====
$(document).on("click", ".vote-btn.upvote", function() {
  var group = $(this).closest('.vote-group');
  var wasVoted = $(this).hasClass('voted');
  group.find('.vote-btn').removeClass('voted');
  if (!wasVoted) $(this).addClass('voted');
});
$(document).on("click", ".vote-btn.downvote", function() {
  var group = $(this).closest('.vote-group');
  var wasVoted = $(this).hasClass('voted');
  group.find('.vote-btn').removeClass('voted');
  if (!wasVoted) $(this).addClass('voted');
});

// ===== FILTER PILLS =====
$(".filter-pill").click(function() {
  $(".filter-pill").removeClass('active');
  $(this).addClass('active');
});

// ===== SIDEBAR CATEGORY LINKS =====
$(".category-link").click(function(e) {
  e.preventDefault();
  $(".category-link").removeClass('active');
  $(this).addClass('active');
});

// ===== SWITCH BETWEEN LOGIN/REGISTER =====
$("#switch-to-register").click(function() {
  setTimeout(function() { $("#register-modal-toggle").prop("checked", true); }, 100);
});
$("#switch-to-login").click(function() {
  setTimeout(function() { $("#login-modal-toggle").prop("checked", true); }, 100);
});

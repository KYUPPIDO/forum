// Check login state and toggle UI accordingly
function initAuthState() {
  fetch('/api/me')
    .then(function(res) { return res.json(); })
    .then(function(data) {
      if (data.logged_in) {
        // Show logged-in UI
        var loggedOut = document.getElementById('nav-logged-out');
        var loggedIn = document.getElementById('nav-logged-in');
        if (loggedOut) loggedOut.style.display = 'none';
        if (loggedIn) loggedIn.style.display = '';

        // Set username in nav
        var navUsername = document.querySelector('.nav-username');
        if (navUsername) navUsername.textContent = data.username;

        // Show all logged-in-only elements
        document.querySelectorAll('.logged-in-only').forEach(function(el) {
          el.style.display = '';
        });
      } else {
        // Show logged-out UI
        var loggedOut = document.getElementById('nav-logged-out');
        var loggedIn = document.getElementById('nav-logged-in');
        if (loggedOut) loggedOut.style.display = '';
        if (loggedIn) loggedIn.style.display = 'none';

        // Hide all logged-in-only elements
        document.querySelectorAll('.logged-in-only').forEach(function(el) {
          el.style.display = 'none';
        });
      }
    })
    .catch(function() {
      // On error, assume logged out
      document.querySelectorAll('.logged-in-only').forEach(function(el) {
        el.style.display = 'none';
      });
    });
}

window.addEventListener('load', initAuthState);

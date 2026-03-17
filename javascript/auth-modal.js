function initAuth() {
    $("#switch-to-register").click(switchToRegister);
    $("#switch-to-login").click(switchToLogin);
}

function switchToRegister() {
    setTimeout(function() { 
        $("#register-modal-toggle").prop("checked", true); 
    }, 100);
}

function switchToLogin() {
    setTimeout(function() { 
        $("#login-modal-toggle").prop("checked", true); 
    }, 100);
}
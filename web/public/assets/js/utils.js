/**
 * shared utilities for Prism.
 */

function escHtml(s) {
    if (!s) return "";
    return String(s)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#039;');
}

function formatDate(str) {
    if (!str) return "";
    const d = new Date(str);
    const now = new Date();
    const diff = now - d;
    const min = Math.floor(diff / 60000);
    const h = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (min < 1) return "À l'instant";
    if (min < 60) return 'Il y a ' + min + 'min';
    if (h < 24) return 'Il y a ' + h + 'h';
    if (days === 1) return 'Hier';
    if (days < 7) return 'Il y a ' + days + ' jours';
    return d.toLocaleDateString('fr-FR', { day: 'numeric', month: 'short', year: 'numeric' });
}

function formatNum(n) {
    if (n >= 1000) return (n / 1000).toFixed(1).replace('.0', '') + 'k';
    return String(n);
}

// ── Auth & UI ──────────────────────────────────────

async function checkAuth() {
    try {
        const res = await fetch(API_URL + '/api/profil', { credentials: 'include' });
        if (!res.ok) {
            updateUI(false);
            return null;
        }
        const data = await res.json();
        updateUI(true, data.username, data.pdp);
        return data;
    } catch (e) {
        updateUI(false);
        return null;
    }
}

function updateUI(isLoggedIn, username = '', pdp = '') {
    const accountBtn = document.getElementById('account-btn');
    const logoutBtn = document.getElementById('logout-btn');
    const accountUsername = document.getElementById('account-username');
    const accountAvatar = document.getElementById('account-avatar');

    if (isLoggedIn) {
        if (accountUsername) accountUsername.textContent = username;
        
        const img = document.getElementById('account-avatar-img');
        const initials = document.getElementById('account-avatar-initials');
        
        if (img && initials) {
            if (pdp) {
                img.src = pdp;
                img.style.display = 'block';
                initials.style.display = 'none';
            } else {
                initials.textContent = username.substring(0, 2).toUpperCase();
                initials.style.display = 'flex';
                img.style.display = 'none';
            }
        }
        if (logoutBtn) logoutBtn.style.display = 'block';
    } else {
        if (accountUsername) accountUsername.textContent = 'Se connecter';
        if (accountBtn) accountBtn.href = '/login.html';
        if (accountAvatar) accountAvatar.style.display = 'none';
        if (logoutBtn) logoutBtn.style.display = 'none';
    }
}

async function handleLogout() {
    try {
        await fetch(API_URL + '/logout', { method: 'POST', credentials: 'include' });
    } finally {
        window.location.href = '/index.html';
    }
}

// Global logout listener if button exists
document.addEventListener('DOMContentLoaded', () => {
    const logoutBtn = document.getElementById('logout-btn');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', handleLogout);
    }
});

let allUsers = [];

function buildCard(u) {
    const initials = u.username.substring(0, 2).toUpperCase();
    const avatarHTML = u.pdp
        ? '<img src="' + u.pdp + '" alt="' + u.username + '">'
        : initials;

    return '<a href="/profilreseau.html?username=' + encodeURIComponent(u.username) + '">' +
        '<div class="member-card">' +
        '<div class="member-top">' +
        '<div class="member-avatar">' + avatarHTML + '</div>' +
        '<div class="member-info">' +
        '<span class="member-name">' + escHtml(u.username) + '</span>' +
        '<span class="member-sub">Membre Prism</span>' +
        '</div>' +
        '</div>' +
        '<div class="member-stats">' +
        '<div class="member-stat">' +
        '<span class="member-stat-num">' + formatNum(u.nbPost) + '</span>' +
        '<span class="member-stat-lbl">Posts</span>' +
        '</div>' +
        '<div class="member-stat">' +
        '<span class="member-stat-num">' + formatNum(u.nbComment) + '</span>' +
        '<span class="member-stat-lbl">Commentaires</span>' +
        '</div>' +
        '<div class="member-stat">' +
        '<span class="member-stat-num">' + formatNum(u.nbLike) + '</span>' +
        '<span class="member-stat-lbl">Likes</span>' +
        '</div>' +
        '</div>' +
        '</div>' +
        '</a>';
}

function renderGrid(users) {
    const grid = document.getElementById('members-grid');
    if (users.length === 0) {
        grid.innerHTML = '<p class="reseau-empty">Aucun membre trouvé.</p>';
        return;
    }
    grid.innerHTML = users.map(buildCard).join('');
}

async function loadReseau() {
    try {
        const res = await fetch(API_URL + '/api/reseau');
        if (!res.ok) throw new Error();
        allUsers = await res.json();
        renderGrid(allUsers);
    } catch (e) {
        const grid = document.getElementById('members-grid');
        if (grid) grid.innerHTML = '<p class="reseau-empty">Impossible de charger les membres.</p>';
    }
}

document.addEventListener('DOMContentLoaded', () => {
    checkAuth();
    loadReseau();

    const searchInput = document.getElementById('search-input');
    if (searchInput) {
        searchInput.addEventListener('input', function () {
            const q = this.value.trim().toLowerCase();
            renderGrid(q
                ? allUsers.filter(u => u.username.toLowerCase().includes(q))
                : allUsers
            );
        });
    }
});

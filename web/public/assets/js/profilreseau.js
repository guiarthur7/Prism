async function loadProfile() {
    const params = new URLSearchParams(window.location.search);
    const username = params.get('username');

    if (!username) {
        window.location.href = '/reseau.html';
        return;
    }

    try {
        const res = await fetch(API_URL + '/get-user?username=' + encodeURIComponent(username));
        if (!res.ok) {
            window.location.href = '/reseau.html';
            return;
        }
        const data = await res.json();

        const targetUsername = document.getElementById('target-username');
        if (targetUsername) targetUsername.textContent = data.username;

        const img = document.getElementById('target-avatar-img');
        const initials = document.getElementById('target-avatar-initials');
        if (data.pdp) {
            if (img) {
                img.src = data.pdp;
                img.style.display = 'block';
            }
            if (initials) initials.style.display = 'none';
        } else {
            if (initials) {
                initials.textContent = data.username.substring(0, 2).toUpperCase();
                initials.style.display = 'flex';
            }
            if (img) img.style.display = 'none';
        }

        const statPosts = document.getElementById('stat-posts');
        const statComments = document.getElementById('stat-comments');
        const statLikes = document.getElementById('stat-likes');

        if (statPosts) statPosts.textContent = data.nbPost || 0;
        if (statComments) statComments.textContent = data.nbComment || 0;
        if (statLikes) statLikes.textContent = data.nbLike || 0;

    } catch (e) {
        console.error(e);
    }
}

function setActiveTab(id) {
    ['stat-post', 'stat-comment', 'stat-like'].forEach(tabId => {
        const el = document.getElementById(tabId);
        if (el) el.classList.toggle('active', tabId === id);
    });
}

async function LoadPosts() {
    setActiveTab('stat-post');
    const params = new URLSearchParams(window.location.search);
    const username = params.get('username');
    const grid = document.getElementById('posts-grid');
    if (grid) grid.innerHTML = '<p class="activity-empty">Chargement des posts…</p>';

    try {
        const res = await fetch(API_URL + '/api/profil/posts?username=' + encodeURIComponent(username), { credentials: 'include' });
        if (!res.ok) throw new Error();
        const data = await res.json();
        if (!data || data.length === 0) {
            if (grid) grid.innerHTML = '<p class="activity-empty">Aucun post pour l\'instant.</p>';
            return;
        }
        if (grid) grid.innerHTML = data.map(p => 
            '<a class="activity-item" href="/post.html?id=' + p.id + '">' +
            '<div class="activity-item-title">' + escHtml(p.titre) + '</div>' +
            '<div class="activity-item-meta">' +
            '<span>♥ ' + p.nbLikes + ' likes</span>' +
            '<span>🗨 ' + p.nbComments + ' commentaires</span>' +
            '<span>👁 ' + p.nbVues + ' vues</span>' +
            '<span>' + formatDate(p.date) + '</span>' +
            '</div>' +
            '</a>'
        ).join('');
    } catch (e) {
        if (grid) grid.innerHTML = '<p class="activity-empty">Erreur de chargement.</p>';
    }
}

async function LoadLike() {
    setActiveTab('stat-like');
    const params = new URLSearchParams(window.location.search);
    const username = params.get('username');
    const grid = document.getElementById('posts-grid');
    if (grid) grid.innerHTML = '<p class="activity-empty">Chargement des likes…</p>';

    try {
        const res = await fetch(API_URL + '/api/profil/likes?username=' + encodeURIComponent(username), { credentials: 'include' });
        if (!res.ok) throw new Error();
        const data = await res.json();
        if (!data || data.length === 0) {
            if (grid) grid.innerHTML = '<p class="activity-empty">Aucun like pour l\'instant.</p>';
            return;
        }
        if (grid) grid.innerHTML = data.map(l => 
            '<a class="activity-item" href="/post.html?id=' + l.id + '">' +
            '<div class="activity-item-title">' + escHtml(l.titre) + '</div>' +
            '<div class="activity-item-meta">' +
            '<span>par ' + escHtml(l.username) + '</span>' +
            '<span>♥ ' + l.nbLikes + '</span>' +
            '<span>🗨 ' + l.nbComments + '</span>' +
            '<span>' + formatDate(l.date) + '</span>' +
            '</div>' +
            '</a>'
        ).join('');
    } catch (e) {
        if (grid) grid.innerHTML = '<p class="activity-empty">Erreur de chargement.</p>';
    }
}

async function LoadComments() {
    setActiveTab('stat-comment');
    const params = new URLSearchParams(window.location.search);
    const username = params.get('username');
    const grid = document.getElementById('posts-grid');
    if (grid) grid.innerHTML = '<p class="activity-empty">Chargement des commentaires…</p>';

    try {
        const res = await fetch(API_URL + '/api/profil/comments?username=' + encodeURIComponent(username), { credentials: 'include' });
        if (!res.ok) throw new Error();
        const data = await res.json();
        if (!data || data.length === 0) {
            if (grid) grid.innerHTML = '<p class="activity-empty">Aucun commentaire pour l\'instant.</p>';
            return;
        }
        if (grid) grid.innerHTML = data.map(c => 
            '<a class="activity-item" href="/post.html?id=' + c.postId + '">' +
            '<div class="activity-item-body">' + escHtml(c.contenu) + '</div>' +
            '<div class="activity-item-sub">Sur : <span>' + escHtml(c.postTitre) + '</span></div>' +
            '<div class="activity-item-meta" style="margin-top:6px;">' +
            '<span>' + formatDate(c.date) + '</span>' +
            '</div>' +
            '</a>'
        ).join('');
    } catch (e) {
        if (grid) grid.innerHTML = '<p class="activity-empty">Erreur de chargement.</p>';
    }
}

document.addEventListener('DOMContentLoaded', () => {
    checkAuth();
    loadProfile();
    LoadPosts();

    const statPost = document.getElementById("stat-post");
    const statLike = document.getElementById("stat-like");
    const statComment = document.getElementById("stat-comment");

    if (statPost) statPost.addEventListener('click', LoadPosts);
    if (statLike) statLike.addEventListener('click', LoadLike);
    if (statComment) statComment.addEventListener('click', LoadComments);
});

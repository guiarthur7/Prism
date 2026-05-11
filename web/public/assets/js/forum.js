let allPosts = [];
let currentSort = 'tous';
let sortDirection = 'desc'; 
let searchQuery = '';
let minLikes = 0;
let minComs = 0;

function buildCard(p) {
    return '<a class="post-card" href="/post.html?id=' + p.id + '">' +
        '<div class="post-head">' +
        '<span class="post-title">' + escHtml(p.titre) + '</span>' +
        '<span class="post-time">' + formatDate(p.date) + '</span>' +
        '</div>' +
        '<div class="post-author">par ' + escHtml(p.username) + '</div>' +
        '<div class="post-footer">' +
        '<span class="post-stat">&#9829; ' + (p.nbLikes || 0) + ' likes</span>' +
        '<span class="post-stat"><span class="label">Msg</span> ' + (p.nbComments || 0) + ' comms</span>' +
        '</div></a>';
}

function renderPosts() {
    let posts = allPosts.slice();
    const modifier = sortDirection === 'desc' ? 1 : -1;

    if (searchQuery) {
        posts = posts.filter(p =>
            p.titre.toLowerCase().includes(searchQuery) ||
            p.username.toLowerCase().includes(searchQuery)
        );
    }

    if (minLikes > 0) {
        posts = posts.filter(p => (p.nbLikes || 0) === minLikes);
    }
    if (minComs > 0) {
        posts = posts.filter(p => (p.nbComments || 0) === minComs);
    }

    if (currentSort === 'recents') {
        posts.sort((a, b) => (new Date(b.date) - new Date(a.date)) * modifier);
    } else if (currentSort === 'populaires') {
        posts.sort((a, b) => ((b.nbLikes || 0) - (a.nbLikes || 0)) * modifier);
    } else if (currentSort === 'commentes') {
        posts.sort((a, b) => ((b.nbComments || 0) - (a.nbComments || 0)) * modifier);
    }

    const list = document.getElementById('post-list');
    if (posts.length === 0) {
        list.innerHTML = '<p style="color:#8491AF;font-family:\'Inter\',sans-serif;font-size:14px;">Aucun post ne correspond à ces critères.</p>';
    } else {
        list.innerHTML = posts.map(buildCard).join('');
    }
}

async function loadPosts() {
    try {
        const res = await fetch(API_URL + '/get-posts');
        if (!res.ok) throw new Error();
        allPosts = await res.json();
        renderPosts();
    } catch (e) {
        document.getElementById('post-list').innerHTML =
            '<p style="color:#8491AF;font-family:\'Inter\',sans-serif;font-size:14px;">Impossible de charger les posts.</p>';
    }
}

document.addEventListener('DOMContentLoaded', () => {
    if (typeof checkAuth === 'function') checkAuth();
    loadPosts();

    const searchInput = document.querySelector('.search-bar input');
    if (searchInput) {
        searchInput.addEventListener('input', function () {
            searchQuery = this.value.trim().toLowerCase();
            renderPosts();
        });
    }

    document.querySelectorAll('.filter-btn').forEach(btn => {
        btn.addEventListener('click', function () {
            const newSort = this.getAttribute('data-sort');
            if (currentSort === newSort) {
                sortDirection = (sortDirection === 'desc') ? 'asc' : 'desc';
            } else {
                sortDirection = 'desc';
                currentSort = newSort;
                document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'));
                this.classList.add('active');
            }
            renderPosts();
        });
    });

    const likeInput = document.getElementById('like-min-input');
    const comsInput = document.getElementById('coms-min-input');

    if (likeInput) {
        likeInput.addEventListener('input', function() {
            minLikes = parseInt(this.value) || 0;
            renderPosts();
        });
    }

    if (comsInput) {
        comsInput.addEventListener('input', function() {
            minComs = parseInt(this.value) || 0;
            renderPosts();
        });
    }
});
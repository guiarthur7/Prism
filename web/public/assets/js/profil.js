let currentUsername = '';
let originalEmail = '';
let activeTab = null;
const tabCache = {};

function setAvatarImg(src, isPreview) {
    const img = document.getElementById('avatar-img');
    const initials = document.getElementById('avatar-initials');
    if (img) {
        img.src = src;
        img.style.display = 'block';
    }
    if (initials) initials.style.display = 'none';

    if (isPreview) {
        const preview = document.getElementById('upload-preview');
        const placeholder = document.getElementById('upload-placeholder');
        if (preview) {
            preview.src = src;
            preview.style.display = 'block';
        }
        if (placeholder) placeholder.style.display = 'none';
    }
}

function showMsg(text, type) {
    const el = document.getElementById('save-msg');
    if (!el) return;
    el.textContent = text;
    el.style.display = 'block';
    if (type === 'success') {
        el.style.background = '#0d2a1a';
        el.style.border = '1px solid #166534';
        el.style.color = '#4ade80';
    } else {
        el.style.background = '#2a0d0d';
        el.style.border = '1px solid #4d1a1a';
        el.style.color = '#f87171';
    }
    clearTimeout(el._timeout);
    el._timeout = setTimeout(function () { el.style.display = 'none'; }, 4000);
}

function toggleEdit(inputId, btnId) {
    const input = document.getElementById(inputId);
    const btn = document.getElementById(btnId);
    if (!input || !btn) return;

    if (input.readOnly) {
        input.readOnly = false;
        input.focus();
        btn.textContent = 'Annuler';
        btn.classList.add('is-cancel');
    } else {
        input.value = inputId === 'input-pseudo' ? currentUsername : originalEmail;
        input.readOnly = true;
        btn.textContent = 'Modifier';
        btn.classList.remove('is-cancel');
    }
}

async function loadProfil() {
    try {
        const res = await fetch(API_URL + '/api/profil', { credentials: 'include' });
        if (!res.ok) {
            window.location.href = '/login.html';
            return;
        }
        const data = await res.json();

        currentUsername = data.username;
        originalEmail = data.email;

        const profilUsername = document.getElementById('profil-username');
        const accountBtn = document.getElementById('account-btn');
        const modalHint = document.getElementById('modal-username-hint');
        const inputPseudo = document.getElementById('input-pseudo');
        const inputEmail = document.getElementById('input-email');

        if (profilUsername) profilUsername.textContent = data.username;
        if (accountBtn) accountBtn.textContent = data.username;
        if (modalHint) modalHint.textContent = data.username;

        if (data.pdp) {
            setAvatarImg(data.pdp, false);
        } else {
            const initials = document.getElementById('avatar-initials');
            if (initials) initials.textContent = data.username.substring(0, 2).toUpperCase();
        }

        if (inputPseudo) inputPseudo.value = data.username;
        if (inputEmail) inputEmail.value = data.email;

        const statPosts = document.getElementById('stat-posts');
        const statComments = document.getElementById('stat-comments');
        const statLikes = document.getElementById('stat-likes');

        if (statPosts) statPosts.textContent = data.nbPost || 0;
        if (statComments) statComments.textContent = data.nbComment || 0;
        if (statLikes) statLikes.textContent = data.nbLike || 0;

    } catch (e) {
        window.location.href = '/login.html';
    }
}

function renderPosts(items) {
    if (!items || items.length === 0)
        return '<p class="activity-empty">Aucun post pour l\'instant.</p>';
    return items.map(p =>
        '<a class="activity-item" href="/post.html?id=' + p.id + '">' +
        '<div class="activity-item-title">' + escHtml(p.titre) + '</div>' +
        '<div class="activity-item-meta">' +
        '<span>♥ ' + p.nbLikes + ' likes</span>' +
        '<span>&#128172; ' + p.nbComments + ' commentaires</span>' +
        '<span>&#128065; ' + p.nbVues + ' vues</span>' +
        '<span>' + formatDate(p.date) + '</span>' +
        '</div>' +
        '</a>'
    ).join('');
}

function renderComments(items) {
    if (!items || items.length === 0)
        return '<p class="activity-empty">Aucun commentaire pour l\'instant.</p>';
    return items.map(c =>
        '<a class="activity-item" href="/post.html?id=' + c.postId + '">' +
        '<div class="activity-item-body">' + escHtml(c.contenu) + '</div>' +
        '<div class="activity-item-sub">Sur : <span>' + escHtml(c.postTitre) + '</span></div>' +
        '<div class="activity-item-meta" style="margin-top:6px;">' +
        '<span>' + formatDate(c.date) + '</span>' +
        '</div>' +
        '</a>'
    ).join('');
}

function renderLikes(items) {
    if (!items || items.length === 0)
        return '<p class="activity-empty">Aucun like pour l\'instant.</p>';
    return items.map(l =>
        '<a class="activity-item" href="/post.html?id=' + l.id + '">' +
        '<div class="activity-item-title">' + escHtml(l.titre) + '</div>' +
        '<div class="activity-item-meta">' +
        '<span>par ' + escHtml(l.username) + '</span>' +
        '<span>♥ ' + l.nbLikes + '</span>' +
        '<span>&#128172; ' + l.nbComments + '</span>' +
        '<span>' + formatDate(l.date) + '</span>' +
        '</div>' +
        '</a>'
    ).join('');
}

async function switchTab(tab) {
    const tabEl = document.getElementById('tab-' + tab);
    const activityEl = document.getElementById('profil-activity');
    const listEl = document.getElementById('activity-list');

    if (activeTab === tab) {
        if (tabEl) tabEl.classList.remove('active');
        if (activityEl) activityEl.style.display = 'none';
        activeTab = null;
        return;
    }
    activeTab = tab;
    ['posts', 'comments', 'likes'].forEach(t => {
        const el = document.getElementById('tab-' + t);
        if (el) el.classList.toggle('active', t === tab);
    });

    if (activityEl) {
        activityEl.style.display = 'block';
        activityEl.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
    if (listEl) listEl.innerHTML = '<p class="activity-empty">Chargement…</p>';

    if (tabCache[tab]) {
        if (listEl) listEl.innerHTML = tabCache[tab];
        return;
    }

    const endpoints = { posts: '/api/profil/posts', comments: '/api/profil/comments', likes: '/api/profil/likes' };
    try {
        const res = await fetch(API_URL + endpoints[tab], { credentials: 'include' });
        if (!res.ok) throw new Error();
        const data = await res.json();
        const html = tab === 'posts' ? renderPosts(data) : tab === 'comments' ? renderComments(data) : renderLikes(data);
        tabCache[tab] = html;
        if (activeTab === tab && listEl) listEl.innerHTML = html;
    } catch {
        if (activeTab === tab && listEl)
            listEl.innerHTML = '<p class="activity-empty">Erreur de chargement.</p>';
    }
}

document.addEventListener('DOMContentLoaded', () => {
    loadProfil();

    const avatarBox = document.getElementById('avatar-upload-box');
    const avatarInput = document.getElementById('avatar-input');
    if (avatarBox && avatarInput) {
        avatarBox.addEventListener('click', () => avatarInput.click());
        avatarInput.addEventListener('change', async (e) => {
            const file = e.target.files[0];
            if (!file) return;

            const reader = new FileReader();
            reader.onload = (ev) => setAvatarImg(ev.target.result, true);
            reader.readAsDataURL(file);

            const formData = new FormData();
            formData.append('avatar', file);

            try {
                const res = await fetch(API_URL + '/api/upload-avatar', {
                    method: 'POST',
                    body: formData,
                    credentials: 'include'
                });
                if (!res.ok) {
                    showMsg(await res.text(), 'error');
                } else {
                    const data = await res.json();
                    setAvatarImg(data.pdp, false);
                }
            } catch (err) {
                showMsg("Erreur lors de l'upload", 'error');
            }
        });
    }

    const btnPseudo = document.getElementById('btn-pseudo');
    if (btnPseudo) btnPseudo.addEventListener('click', () => toggleEdit('input-pseudo', 'btn-pseudo'));

    const btnEmail = document.getElementById('btn-email');
    if (btnEmail) btnEmail.addEventListener('click', () => toggleEdit('input-email', 'btn-email'));

    const btnPassword = document.getElementById('btn-password');
    if (btnPassword) btnPassword.addEventListener('click', () => window.location.href = '/forgot-password.html');

    const btnSave = document.getElementById('btn-save');
    if (btnSave) {
        btnSave.addEventListener('click', async () => {
            const pseudo = document.getElementById('input-pseudo').value.trim();
            const email = document.getElementById('input-email').value.trim();

            if (!pseudo || !email) {
                showMsg('Champs requis manquants', 'error');
                return;
            }

            const formData = new FormData();
            formData.append('username', pseudo);
            formData.append('email', email);

            try {
                const res = await fetch(API_URL + '/api/update-profil', {
                    method: 'POST',
                    body: formData,
                    credentials: 'include'
                });

                if (res.ok) {
                    const data = await res.json();
                    currentUsername = data.username;
                    originalEmail = data.email;

                    const profilUsername = document.getElementById('profil-username');
                    const accountBtn = document.getElementById('account-btn');
                    const modalHint = document.getElementById('modal-username-hint');

                    if (profilUsername) profilUsername.textContent = data.username;
                    if (accountBtn) accountBtn.textContent = data.username;
                    if (modalHint) modalHint.textContent = data.username;

                    const avatarImg = document.getElementById('avatar-img');
                    const hasImg = avatarImg && avatarImg.style.display !== 'none';
                    if (!hasImg) {
                        const initials = document.getElementById('avatar-initials');
                        if (initials) initials.textContent = data.username.substring(0, 2).toUpperCase();
                    }

                    ['input-pseudo', 'input-email'].forEach(id => {
                        const el = document.getElementById(id);
                        if (el) el.readOnly = true;
                    });
                    ['btn-pseudo', 'btn-email'].forEach(id => {
                        const btn = document.getElementById(id);
                        if (btn) {
                            btn.textContent = 'Modifier';
                            btn.classList.remove('is-cancel');
                        }
                    });

                    showMsg('Modifications enregistrées !', 'success');
                } else {
                    showMsg(await res.text(), 'error');
                }
            } catch (err) {
                showMsg('Erreur serveur', 'error');
            }
        });
    }

    const btnDelete = document.getElementById('btn-delete');
    const deleteModal = document.getElementById('delete-modal');
    const cancelDelete = document.getElementById('btn-cancel-delete');
    const confirmDelete = document.getElementById('btn-confirm-delete');
    const deleteInput = document.getElementById('delete-confirm-input');

    if (btnDelete && deleteModal) {
        btnDelete.addEventListener('click', () => {
            if (deleteInput) deleteInput.value = '';
            if (confirmDelete) confirmDelete.disabled = true;
            const errEl = document.getElementById('delete-modal-error');
            if (errEl) errEl.style.display = 'none';
            deleteModal.classList.add('active');
        });
    }

    if (cancelDelete && deleteModal) {
        cancelDelete.addEventListener('click', () => deleteModal.classList.remove('active'));
    }

    if (deleteModal) {
        deleteModal.addEventListener('click', (e) => {
            if (e.target === deleteModal) deleteModal.classList.remove('active');
        });
    }

    if (deleteInput && confirmDelete) {
        deleteInput.addEventListener('input', () => {
            confirmDelete.disabled = (deleteInput.value !== currentUsername);
        });
    }

    if (confirmDelete) {
        confirmDelete.addEventListener('click', async () => {
            try {
                const res = await fetch(API_URL + '/api/delete-profil', {
                    method: 'DELETE',
                    credentials: 'include'
                });
                if (res.ok) {
                    window.location.href = '/index.html';
                } else {
                    const errEl = document.getElementById('delete-modal-error');
                    if (errEl) {
                        errEl.textContent = await res.text();
                        errEl.style.display = 'block';
                    }
                }
            } catch (err) {
                const errEl = document.getElementById('delete-modal-error');
                if (errEl) {
                    errEl.textContent = 'Erreur serveur';
                    errEl.style.display = 'block';
                }
            }
        });
    }

    ['posts', 'comments', 'likes'].forEach(tab => {
        const el = document.getElementById('tab-' + tab);
        if (el) el.addEventListener('click', () => switchTab(tab));
    });
});

let currentUser = '';
let currentPostId = null;
let currentPostData = null;

function avatarHtml(username, pdp) {
    if (pdp) return '<img src="' + escHtml(pdp) + '" alt="">';
    return '<span>' + escHtml(username.substring(0, 2).toUpperCase()) + '</span>';
}

function mediaHtml(media) {
    if (!media) return '';
    const ext = media.split('.').pop().toLowerCase();
    if (['mp4', 'webm', 'mov'].includes(ext)) {
        const type = ext === 'mov' ? 'video/quicktime' : 'video/' + ext;
        return '<div class="post-media"><video controls><source src="' + escHtml(media) + '" type="' + type + '"></video></div>';
    }
    return '<div class="post-media"><img src="' + escHtml(media) + '" alt="Média du post"></div>';
}

function startEdit() {
    const titre = currentPostData.titre;
    const contenu = currentPostData.content || currentPostData.contenu || '';
    const media = currentPostData.media || '';
    const titleEl = document.getElementById('post-detail-title');
    const contentEl = document.getElementById('post-detail-content');
    const ownerActions = document.getElementById('post-owner-actions');

    if (titleEl) titleEl.outerHTML = '<input class="post-edit-title" id="edit-titre-input" value="' + escHtml(titre) + '">';
    if (contentEl) contentEl.outerHTML = '<textarea class="post-edit-content" id="edit-contenu-input">' + escHtml(contenu) + '</textarea>';
    
    const mediaBlock = document.getElementById('post-media-block');
    if (mediaBlock) mediaBlock.remove();

    if (ownerActions) {
        ownerActions.innerHTML =
            '<div class="post-edit-actions">' +
              (media ? '<p style="font-size:12px;color:#8491AF;font-family:\'Inter\',sans-serif;margin:0;">Média actuel conservé sauf si tu en sélectionnes un nouveau.</p>' : '') +
              '<label class="c-label" style="font-size:12px;color:#8491AF;font-family:\'Inter\',sans-serif;">Nouveau média <span style="color:#3A4260;">(optionnel · JPG PNG GIF WEBP MP4 WEBM MOV · max 100 Mo)</span></label>' +
              '<input type="file" id="edit-media-input" accept=".jpg,.jpeg,.png,.gif,.webp,.mp4,.webm,.mov" style="color:#8491AF;font-family:\'Inter\',sans-serif;font-size:13px;">' +
              '<div class="post-edit-actions" style="margin-top:8px;">' +
                '<button class="btn-save-post" onclick="saveEdit()">Enregistrer</button>' +
                '<button class="btn-cancel-edit" onclick="loadPost()">Annuler</button>' +
              '</div>' +
            '</div>';
    }
}

async function saveEdit() {
    const titreEl = document.getElementById('edit-titre-input');
    const contenuEl = document.getElementById('edit-contenu-input');
    const titre = titreEl ? titreEl.value.trim() : '';
    const contenu = contenuEl ? contenuEl.value.trim() : '';
    if (!titre) return;
    const fd = new FormData();
    fd.append('titre', titre);
    fd.append('contenu', contenu);
    const mediaInput = document.getElementById('edit-media-input');
    if (mediaInput && mediaInput.files[0]) {
        fd.append('media', mediaInput.files[0]);
    }
    try {
        const res = await fetch(API_URL + '/api/update-post?id=' + encodeURIComponent(currentPostId), {
            method: 'PUT',
            credentials: 'include',
            body: fd
        });
        if (!res.ok) throw new Error(await res.text());
        loadPost();
    } catch (e) {
        alert('Erreur : ' + (e.message || 'modification impossible'));
    }
}

function openDeleteModal() {
    const modal = document.getElementById('delete-modal-overlay');
    if (modal) modal.classList.add('active');
}

function closeDeleteModal() {
    const modal = document.getElementById('delete-modal-overlay');
    if (modal) modal.classList.remove('active');
}

async function confirmDelete() {
    try {
        const res = await fetch(API_URL + '/api/delete-post?id=' + encodeURIComponent(currentPostId), {
            method: 'DELETE',
            credentials: 'include'
        });
        if (!res.ok) throw new Error();
        window.location.href = '/forum.html';
    } catch {
        closeDeleteModal();
        alert('Erreur lors de la suppression.');
    }
}

function updateLikeBtn(liked, count) {
    const btn = document.getElementById('like-btn');
    if (!btn) return;
    btn.innerHTML = (liked ? '♥' : '♡') + ' ' + count + ' likes';
    liked ? btn.classList.add('liked') : btn.classList.remove('liked');
    const el = document.getElementById('info-likes');
    if (el) el.textContent = count;
}

async function loadLikeStatus(postId) {
    try {
        const res = await fetch(API_URL + '/api/like-status?postId=' + encodeURIComponent(postId), { credentials: 'include' });
        if (!res.ok) return;
        const data = await res.json();
        updateLikeBtn(data.liked, data.count);
    } catch {}
}

async function toggleLike() {
    if (!currentUser) { window.location.href = '/login.html'; return; }
    try {
        const res = await fetch(API_URL + '/api/toggle-like?postId=' + encodeURIComponent(currentPostId), {
            method: 'POST', credentials: 'include'
        });
        if (!res.ok) throw new Error();
        const data = await res.json();
        updateLikeBtn(data.liked, data.count);
    } catch {
        loadLikeStatus(currentPostId);
    }
}

async function loadComments(postId) {
    const list = document.getElementById('comments-list');
    if (!list) return;
    try {
        const res = await fetch(API_URL + '/api/comments?postId=' + encodeURIComponent(postId));
        if (!res.ok) throw new Error();
        const comments = await res.json();
        const count = comments ? comments.length : 0;

        list.innerHTML = count === 0
            ? '<p class="no-comments">Aucun commentaire pour l\'instant.</p>'
            : comments.map(c =>
                '<div class="post-comment">' +
                  '<div class="post-comment-head">' +
                    '<div class="post-comment-author">' +
                      '<div class="post-comment-avatar">' + (c.pdp ? '<img src="' + escHtml(c.pdp) + '" alt="">' : escHtml(c.username.substring(0, 2).toUpperCase())) + '</div>' +
                      '<span class="post-comment-name">' + escHtml(c.username) + '</span>' +
                    '</div>' +
                    '<span class="post-comment-time">' + formatDate(c.date) + '</span>' +
                  '</div>' +
                  '<p class="post-comment-text">' + escHtml(c.contenu) + '</p>' +
                '</div>'
            ).join('');

        const titleEl = document.getElementById('comments-title');
        if (titleEl) titleEl.innerHTML = 'Commentaires <span class="comments-count">(' + count + ')</span>';
        const sidebarEl = document.getElementById('info-comments');
        if (sidebarEl) sidebarEl.textContent = count;
    } catch {
        const list2 = document.getElementById('comments-list');
        if (list2) list2.innerHTML = '<p class="no-comments">Erreur chargement commentaires.</p>';
    }
}

async function submitComment() {
    if (!currentUser) { window.location.href = '/login.html'; return; }
    const input = document.getElementById('comment-input');
    const contenu = input ? input.value.trim() : '';
    if (!contenu) return;
    const sendBtn = document.getElementById('comment-send-btn');
    if (sendBtn) sendBtn.disabled = true;
    try {
        const res = await fetch(API_URL + '/api/comment', {
            method: 'POST',
            credentials: 'include',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ postId: parseInt(currentPostId), contenu })
        });
        if (!res.ok) throw new Error();
        if (input) input.value = '';
        await loadComments(currentPostId);
    } catch {
        alert('Erreur lors de l\'envoi du commentaire.');
    } finally {
        if (sendBtn) sendBtn.disabled = false;
    }
}

async function loadPost() {
    const params = new URLSearchParams(window.location.search);
    const id = params.get('id');
    const mainEl = document.getElementById('post-main');
    if (!id) {
        if (mainEl) mainEl.innerHTML = '<p style="color:#8491AF;font-family:\'Inter\',sans-serif;">Aucun post spécifié.</p>';
        return;
    }
    currentPostId = id;

    try {
        const res = await fetch(API_URL + '/get-post?id=' + encodeURIComponent(id));
        if (!res.ok) throw new Error();
        const p = await res.json();
        currentPostData = p;

        document.title = escHtml(p.titre) + ' — Prism.';

        const infoLikes = document.getElementById('info-likes');
        const infoComments = document.getElementById('info-comments');
        const infoViews = document.getElementById('info-views');
        const infoDate = document.getElementById('info-date');
        const sidebar = document.getElementById('post-sidebar');

        if (infoLikes) infoLikes.textContent = p.nbLikes || 0;
        if (infoComments) infoComments.textContent = p.nbComments || 0;
        if (infoViews) infoViews.textContent = p.nbVues || 1;
        if (infoDate) infoDate.textContent = formatDate(p.date);
        if (sidebar) sidebar.style.display = 'flex';

        const isOwner = currentUser !== '' && currentUser === p.username;
        const rawContenu = p.content || p.contenu || '';

        const ownerActionsHtml = isOwner
            ? '<div class="post-owner-actions" id="post-owner-actions">' +
                '<button class="btn-edit-post" onclick="startEdit()">Modifier</button>' +
                '<button class="btn-delete-post" onclick="openDeleteModal()">Supprimer</button>' +
              '</div>'
            : '';

        if (mainEl) {
            mainEl.innerHTML =
                '<h1 class="post-detail-title" id="post-detail-title">' + escHtml(p.titre) + '</h1>' +

                '<div class="post-author-card">' +
                  '<div class="post-author-left">' +
                    '<div class="post-author-avatar">' + avatarHtml(p.username, p.pdp) + '</div>' +
                    '<div>' +
                      '<div class="post-author-name">' + escHtml(p.username) + '</div>' +
                      '<div class="post-author-date">Publié ' + formatDate(p.date) + '</div>' +
                    '</div>' +
                  '</div>' +
                  '<div class="post-views-badge">' +
                    '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>' +
                    (p.nbVues || 1) + ' vues' +
                  '</div>' +
                '</div>' +

                '<div class="post-detail-content" id="post-detail-content">' + escHtml(rawContenu) + '</div>' +

                (p.media ? '<div id="post-media-block">' + mediaHtml(p.media) + '</div>' : '') +

                '<div class="post-actions">' +
                  '<button class="post-action-btn" id="like-btn">♡ ' + (p.nbLikes || 0) + ' likes</button>' +
                  '<button class="post-action-btn" id="share-btn">Partager</button>' +
                '</div>' +

                ownerActionsHtml +

                '<div class="post-comments-section">' +
                  '<p class="post-comments-title" id="comments-title">Commentaires <span class="comments-count">(' + (p.nbComments || 0) + ')</span></p>' +
                  '<div id="comments-list"><p class="no-comments">Chargement…</p></div>' +
                  '<div class="post-comment-input-row">' +
                    '<input class="post-comment-input" id="comment-input" type="text" placeholder="' + (currentUser ? 'Ajouter un commentaire…' : 'Connectez-vous pour commenter') + '">' +
                    '<button class="post-comment-send" id="comment-send-btn">Envoyer</button>' +
                  '</div>' +
                '</div>';

            const likeBtn = document.getElementById('like-btn');
            const shareBtn = document.getElementById('share-btn');
            const sendBtn = document.getElementById('comment-send-btn');
            const commentInput = document.getElementById('comment-input');

            if (likeBtn) likeBtn.addEventListener('click', toggleLike);
            if (shareBtn) {
                shareBtn.addEventListener('click', function () {
                    navigator.clipboard.writeText(location.href)
                        .then(() => { this.textContent = 'Copié !'; setTimeout(() => this.textContent = 'Partager', 2000); })
                        .catch(() => {});
                });
            }
            if (sendBtn) sendBtn.addEventListener('click', submitComment);
            if (commentInput) {
                commentInput.addEventListener('keydown', function (e) {
                    if (e.key === 'Enter') submitComment();
                });
            }
        }

        await Promise.all([loadComments(p.id), loadLikeStatus(p.id)]);

    } catch (e) {
        if (mainEl) mainEl.innerHTML = '<p style="color:#8491AF;font-family:\'Inter\',sans-serif;">Impossible de charger ce post.</p>';
    }
}

document.addEventListener('DOMContentLoaded', async () => {
    const authData = await checkAuth();
    if (authData) currentUser = authData.username;
    loadPost();

    const modalCancel = document.getElementById('modal-cancel-btn');
    const modalConfirm = document.getElementById('modal-confirm-btn');
    const modalOverlay = document.getElementById('delete-modal-overlay');

    if (modalCancel) modalCancel.addEventListener('click', closeDeleteModal);
    if (modalConfirm) modalConfirm.addEventListener('click', confirmDelete);
    if (modalOverlay) {
        modalOverlay.addEventListener('click', (e) => {
            if (e.target === modalOverlay) closeDeleteModal();
        });
    }
});

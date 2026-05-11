const ALLOWED_EXTS = ['jpg','jpeg','png','gif','webp','mp4','webm','mov'];
const MAX_SIZE = 100 * 1024 * 1024;

function fmtSize(bytes) {
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(0) + ' Ko';
    return (bytes / (1024 * 1024)).toFixed(1) + ' Mo';
}

function handleFile(file) {
    const mediaError = document.getElementById('media-error');
    const mediaInput = document.getElementById('media-input');
    const uploadName = document.getElementById('upload-name');
    const uploadSize = document.getElementById('upload-size');
    const uploadThumb = document.getElementById('upload-thumb');
    const uploadPlaceholder = document.getElementById('upload-placeholder');
    const uploadPreview = document.getElementById('upload-preview');

    if (mediaError) mediaError.style.display = 'none';
    const ext = file.name.split('.').pop().toLowerCase();
    
    if (!ALLOWED_EXTS.includes(ext)) {
        if (mediaError) {
            mediaError.textContent = 'Format non autorisé (JPG, PNG, GIF, WEBP, MP4, WEBM, MOV).';
            mediaError.style.display = 'block';
        }
        if (mediaInput) mediaInput.value = '';
        return;
    }
    
    if (file.size > MAX_SIZE) {
        if (mediaError) {
            mediaError.textContent = 'Fichier trop volumineux (max 100 Mo).';
            mediaError.style.display = 'block';
        }
        if (mediaInput) mediaInput.value = '';
        return;
    }

    if (uploadName) uploadName.textContent = file.name;
    if (uploadSize) uploadSize.textContent = fmtSize(file.size);
    
    const isImage = ['jpg','jpeg','png','gif','webp'].includes(ext);
    if (isImage) {
        const reader = new FileReader();
        reader.onload = e => { 
            if (uploadThumb) {
                uploadThumb.src = e.target.result; 
                uploadThumb.style.display = 'block'; 
            }
        };
        reader.readAsDataURL(file);
    } else {
        if (uploadThumb) uploadThumb.style.display = 'none';
    }
    
    if (uploadPlaceholder) uploadPlaceholder.style.display = 'none';
    if (uploadPreview) uploadPreview.style.display = 'flex';
}

function updateCounters() {
    const titleInput = document.getElementById('input-title');
    const contentInput = document.getElementById('input-content');
    const titleCount = document.getElementById('title-count');
    const contentCount = document.getElementById('content-count');
    const publishBtn = document.getElementById('btn-publish');

    const tLen = titleInput ? titleInput.value.length : 0;
    const cLen = contentInput ? contentInput.value.length : 0;
    
    if (titleCount) {
        titleCount.textContent = tLen + ' / 120';
        titleCount.classList.toggle('warn', tLen > 100);
    }
    if (contentCount) {
        contentCount.textContent = cLen + ' / 4000';
        contentCount.classList.toggle('warn', cLen > 3500);
    }
    if (publishBtn) publishBtn.disabled = (tLen === 0 || cLen === 0);
}

document.addEventListener('DOMContentLoaded', async () => {
    checkAuth().then(data => {
        if (!data) window.location.href = '/login.html';
    });

    const titleInput = document.getElementById('input-title');
    const contentInput = document.getElementById('input-content');
    if (titleInput) titleInput.addEventListener('input', updateCounters);
    if (contentInput) contentInput.addEventListener('input', updateCounters);

    const mediaInput = document.getElementById('media-input');
    const uploadZone = document.getElementById('upload-zone');
    const uploadRemove = document.getElementById('upload-remove');
    const uploadPlaceholder = document.getElementById('upload-placeholder');
    const uploadPreview = document.getElementById('upload-preview');
    const uploadThumb = document.getElementById('upload-thumb');

    if (uploadZone && mediaInput) {
        uploadZone.addEventListener('click', () => mediaInput.click());
        mediaInput.addEventListener('change', () => { if (mediaInput.files[0]) handleFile(mediaInput.files[0]); });

        uploadZone.addEventListener('dragover', e => { e.preventDefault(); uploadZone.classList.add('drag-over'); });
        uploadZone.addEventListener('dragleave', () => uploadZone.classList.remove('drag-over'));
        uploadZone.addEventListener('drop', e => {
            e.preventDefault();
            uploadZone.classList.remove('drag-over');
            const file = e.dataTransfer.files[0];
            if (file) {
                const dt = new DataTransfer();
                dt.items.add(file);
                mediaInput.files = dt.files;
                handleFile(file);
            }
        });
    }

    if (uploadRemove) {
        uploadRemove.addEventListener('click', e => {
            e.stopPropagation();
            if (mediaInput) mediaInput.value = '';
            if (uploadThumb) {
                uploadThumb.src = '';
                uploadThumb.style.display = 'none';
            }
            if (uploadPreview) uploadPreview.style.display = 'none';
            if (uploadPlaceholder) uploadPlaceholder.style.display = 'flex';
        });
    }

    const postForm = document.getElementById('post-form');
    if (postForm) {
        postForm.addEventListener('submit', async function (e) {
            e.preventDefault();
            const errorEl = document.getElementById('error-msg');
            const publishBtn = document.getElementById('btn-publish');
            
            if (errorEl) errorEl.style.display = 'none';
            if (publishBtn) {
                publishBtn.disabled = true;
                publishBtn.textContent = 'Publication...';
            }

            try {
                const res = await fetch(API_URL + '/create-post', {
                    method: 'POST',
                    body: new FormData(e.target),
                    credentials: 'include'
                });
                if (res.ok) {
                    window.location.href = '/forum.html';
                } else {
                    if (errorEl) {
                        errorEl.textContent = (await res.text()) || 'Erreur lors de la publication.';
                        errorEl.style.display = 'block';
                    }
                    if (publishBtn) {
                        publishBtn.disabled = false;
                        publishBtn.textContent = 'Publier';
                    }
                }
            } catch (err) {
                if (errorEl) {
                    errorEl.textContent = 'Impossible de contacter le serveur.';
                    errorEl.style.display = 'block';
                }
                if (publishBtn) {
                    publishBtn.disabled = false;
                    publishBtn.textContent = 'Publier';
                }
            }
        });
    }
});

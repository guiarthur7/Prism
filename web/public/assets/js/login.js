fetch(API_URL + '/api/profil', { credentials: 'include' })
	.then(function (r) { if (r.ok) window.location.replace('/forum.html'); });

document.getElementById('login-form').addEventListener('submit', function (e) {
	e.preventDefault();
	const errorEl = document.getElementById('error-msg');
	errorEl.style.display = 'none';

	fetch(API_URL + '/login', {
		method: 'POST',
		body: new FormData(e.target),
		credentials: 'include'
	}).then(function (r) {
		if (r.ok) {
			window.location.href = '/forum.html';
		} else {
			r.text().then(function (msg) {
				errorEl.textContent = msg;
				errorEl.style.display = 'block';
			});
		}
	});
});
